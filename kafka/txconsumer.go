package kafka

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"blockchain.txbooster/blockchain"
	"blockchain.txbooster/cmd/common"
	"blockchain.txbooster/model"
	"blockchain.txbooster/utils"
	"github.com/Shopify/sarama"
)

const (
	RegisterMember = "1"
	TransferCoin   = "2"
)

const (
	RegisterWalletOffset = 2
	SenderWalletOffset   = 2
	ReceiverWalletOffset = 3
)

type Consumer struct {
	fSetup *blockchain.FabricSetup

	ready             chan bool
	ctx               context.Context
	client            sarama.ConsumerGroup
	messageToFetch    int
	noMessageToFetch  int
	batchMessageCount int

	txBatchCount int

	startTime   time.Time
	curTime     time.Time
	elapsedTime int64

	txBuffer      *TxBuffer
	txKeyRegistry *model.TxKeyRegistry
	msgCount      uint64
}

var (
	startTime     time.Time
	eventListener *utils.EventListener
)

func getGID() uint64 {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	b = b[:bytes.IndexByte(b, ' ')]
	n, _ := strconv.ParseUint(string(b), 10, 64)
	return n
}

func insertStringSlice(s, new []string, index int) []string {
	return append(s[:index], append(new, s[index:]...)...)
}

func (c *Consumer) Initialize(f *blockchain.FabricSetup) error {

	config = common.NewConfig()

	if config.Kafka.LogOutput {
		sarama.Logger = utils.Info
	}

	c.fSetup = f

	c.txBuffer = NewTxBuffer()
	c.txBuffer.Initialize(config.Batch.Count, config.Batch.MaxBytesPerTx)

	c.txKeyRegistry = model.NewTxKeyRegistry()
	c.txKeyRegistry.Initialize()

	kafkaVersion, err := sarama.ParseKafkaVersion(config.Kafka.Version)
	if err != nil {
		//panic(err)
		return err
	}

	saramaConfig := sarama.NewConfig()
	saramaConfig.Version = kafkaVersion
	saramaConfig.ClientID = config.Kafka.ConsumerClientID

	if config.Kafka.OffsetOldest {
		saramaConfig.Consumer.Offsets.Initial = sarama.OffsetOldest
	}

	c.ctx = context.Background()
	var brokers []string
	brokers = strings.Split(config.Kafka.Brokers, ",")
	c.client, err = sarama.NewConsumerGroup(brokers, config.Kafka.ConsumerGroupID, saramaConfig)
	if err != nil {
		//panic(err)
		return err
	}

	c.msgCount = 0

	eventListener = utils.NewEventListener("result")

	return nil
}

func (c *Consumer) RunConsumer() {
	logger.Info("RunConsumer is running...")
	startTime = time.Now()

	go func() {
		for {
			c.ready = make(chan bool, 0)
			topics := strings.Split(config.Kafka.Topics, ",")
			err := c.client.Consume(c.ctx, topics, c)
			if err != nil {
				panic(err)
			}
		}
	}()

	go func() {
		for {
			if c.checkSendTransaction() {
				c.sendTransaction()
				c.startTime = time.Now()
			}

			time.Sleep(100 * time.Millisecond)
		}
	}()

	<-c.ready // Await till the consumer has been set up
	logger.Info("Sarama consumer up and running!...")

	// trap SIGINT to trigger a shutdown.
	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)

	<-sigterm // Await a sigterm signal before safely closing the consumer

	err := c.client.Close()
	if err != nil {
		panic(err)
	}
}

// Setup is run at the beginning of a new session, before ConsumeClaim
func (c *Consumer) Setup(sarama.ConsumerGroupSession) error {
	// Mark the consumer as ready
	close(c.ready)
	return nil
}

// Cleanup is run at the end of a session, once all ConsumeClaim goroutines have exited
func (c *Consumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages().
func (c *Consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {

	// NOTE:
	// Do not move the code below to a goroutine.
	// The `ConsumeClaim` itself is called within a goroutine, see:
	// https://github.com/Shopify/sarama/blob/master/consumer_group.go#L27-L29

	//logger.Info("ConsumeClaim begin goroutine id: ", getGID())
	for message := range claim.Messages() {
		//logger.Infof("Message claimed: value = %s, timestamp = %v, topic = %s", string(message.Value), message.Timestamp, message.Topic)
		fmt.Printf("Message claimed: value = %s, timestamp = %v, topic = %s", string(message.Value), message.Timestamp, message.Topic)
		c.msgCount++
		//logger.Info("Received messages", string(message.Value))
		c.aggregateTransaction(string(message.Value))

		//logger.Info("ConsumeClaim goroutine id: ", getGID())

		if c.checkSendTransaction() {
			c.sendTransaction()
			c.startTime = time.Now()
		}
		session.MarkMessage(message, "")
	}

	return nil
}

func (c *Consumer) sendTransaction() {
	if c.batchMessageCount <= 0 {
		return
	}

	logger.Info("sendTransaction")
	logger.Info("batchMessageCount : ", c.batchMessageCount)

	c.txBuffer.SetFirst(strconv.Itoa(c.batchMessageCount))

	c.messageToFetch = 0
	c.batchMessageCount = 0

	tempTxArray := c.txBuffer.ToCopy()

	func() {
		c.txBuffer.Initialize(config.Batch.Count, config.Batch.MaxBytesPerTx)
		c.txKeyRegistry.Clear()
		c.msgCount = 0
	}()

	go func() {
		results, _ := c.fSetup.Invoke("batchProcess", tempTxArray)

		for i, val := range results {
			_ = i
			//logger.Info("i: ", i, ", val[\"UUID\"] : ", val["UUID"], ", val[\"code\"] : ", val["code"])
			eventListener.Emit(val["uuid"], val["code"])
		}
		elapsedTime := time.Since(startTime).Nanoseconds() / 1000000
		logger.Info("elapsedTime : ", elapsedTime)
	}()
}

func (c *Consumer) checkSendTransaction() bool {

	c.elapsedTime = time.Since(c.startTime).Nanoseconds() / 1000000

	if c.batchMessageCount >= config.Batch.Count || c.elapsedTime >= config.Batch.LingerMs {
		//logger.Info("checkSendTransaction: ", c.batchMessageCount, c.txBatchCount, c.elapsedTime, c.txLingerMs)
		c.elapsedTime = 0
		return true
	}

	return false
}

func (c *Consumer) aggregateTransaction(tx string) {
	txArr := strings.Split(tx, ",")
	isDuplicate := false

	if txArr[1] == RegisterMember {
		isDuplicate = !c.txKeyRegistry.Set(txArr[RegisterWalletOffset], tx)
	} else if txArr[1] == TransferCoin {
		isDuplicate = !c.txKeyRegistry.Set(txArr[SenderWalletOffset], tx)
		//log.info("isDuplicate1: " + isDuplicate + ", txArr[2]: " + txArr[2])
		if !isDuplicate {
			isDuplicate = !c.txKeyRegistry.Set(txArr[ReceiverWalletOffset], tx)
			//log.info("isDuplicate2: " + isDuplicate + ", txArr[2]: " + txArr[2])
		}
	}

	if isDuplicate {
		logger.Info(txArr[2], " duplicated")
		//if err := c.redisClient.Set(txArr[0], "400"); err != nil {
		//	logger.Errorf(err.Error())
		//	return
		//}

		//txProducer.runProducer(tx)
	} else {
		c.batchMessageCount++
		//logger.Info("batchMessageCount : ", c.batchMessageCount)
		//logger.Info("txArr : ", txArr)

		if c.batchMessageCount == 1 {
			c.txBuffer.Append(1, txArr...)
		} else {
			c.txBuffer.Append(0, txArr...)
		}

		//logger.Info("txArray : ", c.txArray)
	}
}
