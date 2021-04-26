/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - util.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"net/http"

	"blockchain.txbooster/cmd/common"

	"github.com/gin-gonic/gin"
)

func root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "test"})
	return
}

// @Summary Get Active Queue Size
// @Description Get active queues' size
// @Tags queue
// @Accept x-www-form-urlencoded
// @Produce  json
// @Success 200 {object} common.ResponseQueueSize "OK"
// @Router /queue/count [get]
func getQueueSize(c *gin.Context) {
	res := common.ResponseQueueSize{}
	res.Results = make([]common.QueueStatus, 0)

	for _, mq := range queueList.Get() {
		res.Results = append(res.Results, common.QueueStatus{
			Id:   mq.GetId(),
			Size: mq.GetSize(),
		})
	}
	c.JSON(http.StatusOK, res)
}

func ping(c *gin.Context) {
	args := []string{
		c.PostForm("ping"),
	}
	res := map[string]interface{}{
		"status":  200,
		"message": "",
	}

	for _, arg := range args {
		if arg == "" {
			res["status"] = http.StatusBadRequest
			res["message"] = "Incorrect arguments. Expecting 5 arguments"
			c.JSON(res["status"].(int), res)
			return
		}
	}

	response, err := fSetup.SingleInvoke("ping", args)
	if err != nil {
		logger.Error(err.Error())
		res["status"] = http.StatusInternalServerError
		res["message"] = err.Error()
		c.JSON(res["status"].(int), res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", args, response)

	c.JSON(http.StatusOK, response)
}

func pong(c *gin.Context) {
	key := []string{c.Query("pong")}
	res := map[string]interface{}{
		"status":  200,
		"message": "",
	}

	response, err := fSetup.SingleInvoke("pong", key)
	if err != nil {
		logger.Error(err.Error())
		res["status"] = http.StatusInternalServerError
		res["message"] = err.Error()
		c.JSON(res["status"].(int), res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", key, response)

	c.JSON(http.StatusOK, response)
}
