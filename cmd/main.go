package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"strconv"

	"blockchain.txbooster/blockchain"
	"blockchain.txbooster/cmd/common"
	"blockchain.txbooster/cmd/server"
	"blockchain.txbooster/db"
	"blockchain.txbooster/queue"
	"blockchain.txbooster/utils"
	_ "github.com/dimiro1/banner/autoload"
	"go.uber.org/zap"
)

var (
	logger        *utils.Logger
	eventListener *utils.EventListener
	messageQueue  *queue.MessageQueue
	queueList     []*queue.MessageQueue
	config        *common.Config
	Active        bool
	MongoDB       *db.MongoDB
)

func getGID() uint64 {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	b = b[:bytes.IndexByte(b, ' ')]
	n, _ := strconv.ParseUint(string(b), 10, 64)
	return n
}

func initialize() error {
	logger = utils.NewLogger()
	logger.InitLogger()

	config = common.NewConfig()

	var err error
	if config, err = common.LoadConfig(); err != nil {
		return err
	}

	eventListener = utils.NewEventListener("result")

	// initialize trade queue
	queueCount := config.Queue.Count
	queueList = make([]*queue.MessageQueue, 0)
	for i := 0; i < queueCount; i++ {
		newQueue := new(queue.MessageQueue)
		newQueue.Initialize()
		newQueue.SetId(i)
		queueList = append(queueList, newQueue)
	}

	// default queue
	messageQueue = queue.NewMessageQueue()
	messageQueue.Initialize()

	Active = true

	return nil
}

func run() {

	fSetup := blockchain.FabricSetup{

		OrdererID:       config.Fabric.OrdererID,
		ChannelID:       config.Fabric.ChannelID,
		ChannelConfig:   config.Fabric.ChannelConfig,
		ChainCodeID:     config.Fabric.ChainCodeID,
		ChainCodeGoPath: os.Getenv("GOPATH"),
		ChainCodePath:   config.Fabric.ChainCodePath,
		OrgAdmin:        config.Fabric.OrgAdmin,
		OrgName:         config.Fabric.OrgName,
		ConfigFile:      config.Fabric.ConfigFile,
		UserName:        config.Fabric.UserName,
	}

	err := fSetup.Initialize(false)
	if err != nil {
		logger.Error("Unable to initialize the Fabric SDK: %+v\n", zap.Error(err))
		return
	}

	defer fSetup.CloseSDK()

	if config.Fabric.ChainCodeInstall {
		err = fSetup.InstallAndInstantiateCC()
		if err != nil {
			logger.Error("Unable to install and instantiate the chaincode: %v\n", zap.Error(err))
			return
		}
	}

	err = fSetup.CreateClient()
	if err != nil {
		logger.Error("CreateClient error: %v\n", zap.Error(err))
	}

	router := server.SetupRouter(&fSetup, queueList)

	go func() {
		if err := router.Run(":8080"); err != nil {
			logger.Error(err.Error())
			return
		}
	}()

	// consumer := queue.Consumer{}
	// if err := consumer.Initialize(&fSetup); err != nil {
	// 	logger.Error(err.Error())
	// }
	// consumer.RunConsumer()

	for _, q := range queueList {
		consumer := &queue.Consumer{}
		if err := consumer.Initialize(&fSetup, q); err != nil {
			logger.Error(err.Error())
		}
		go consumer.RunConsumer()
	}

	fmt.Scanln()
}

func finalize() {
	// logger.Finalize()
}

// @title NURI Blockchain TxBooster REST API
// @version 1.0
// @description 거래소에서 발생하는 트랜젝션을 블록체인상의 분산원장에 기록하기 위하여 거래소와의 연동에 사용되는 API 제공을 목적으로 함.

// @contact.name API Support
// @contact.email syna@nuritelecom.com

// @host txbooster:8080
// @BasePath /api/v1
func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	if err := initialize(); err != nil {
		logger.Error(err.Error())
		return
	}

	defer finalize()

	logger.Info("TxBooster started...")

	go run()

	end := make(chan string)

	<-end
}
