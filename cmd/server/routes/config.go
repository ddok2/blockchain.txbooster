/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - config.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"fmt"
	"io"
	"os"
	"time"

	"blockchain.txbooster/blockchain"
	"blockchain.txbooster/cmd/common"
	_ "blockchain.txbooster/cmd/docs"
	"blockchain.txbooster/queue"
	"blockchain.txbooster/utils"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"
)

const (
	constRegisterUser = "1"
	constTransferCoin = "2"
	contPayment       = "4"
)

var (
	logger        *utils.Logger
	eventListener *utils.EventListener
	queueList     *queue.QueueList
	fSetup        *blockchain.FabricSetup
	config        *common.Config
)

func NewRouter(f *blockchain.FabricSetup, q *queue.QueueList, c *common.Config) *gin.Engine {
	logger = utils.NewLogger()
	config = c

	eventListener = utils.NewEventListener("result")
	queueList = q

	fSetup = f

	if os.Getenv("TXBOOSTER_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	logFileName := "./log/access-" + time.Now().Format("2006-01-02-150405") + ".log"
	pip, _ := os.Create(logFileName)
	gin.DefaultWriter = io.MultiWriter(pip)

	r := gin.New()
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC822Z),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))
	r.Use(gzip.Gzip(gzip.BestSpeed))
	r.Use(gin.Recovery())

	api := r.Group(`/api`)
	{
		v2 := api.Group(`/v2`)
		{
			if os.Getenv("TXBOOSTER_MODE") != "release" {
				v2.GET("/swagger/*any",
					ginSwagger.WrapHandler(swaggerFiles.Handler))
			}

			v2.GET("/queue/count", getQueueSize)

			v2.POST("/wallet", createWallet)

			v2.POST("/user", createUser)
			v2.PUT("/user", updateUser)

			v2.POST("/issue", issueCoin)
			v2.POST("/trade", transferCoin)
			v2.POST("/trade/rollback", rollback)
			v2.POST("/payment", payment)

			discount := v2.Group("/discount")
			{
				discount.POST("/issue", issueDiscountToken)
				discount.POST("/order", orderDiscountToken)
			}

			kiosk := v2.Group("/kiosk")
			{
				kiosk.POST("/", createKiosk)
				kiosk.PUT("/", updateKiosk)
				kiosk.POST("/contract", createKioskContract)
				kiosk.PUT("/contract", updateKioskContract)

			}

			t := v2.Group("/test")
			{
				t.POST("/ping", ping)
				t.GET("/pong", pong)
			}
		}
	}
	r.HEAD("/", root)

	return r
}
