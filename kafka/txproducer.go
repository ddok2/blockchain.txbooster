package kafka

import (
	"os"
	"os/signal"
	"strings"

	"blockchain.txbooster/cmd/common"
	"blockchain.txbooster/utils"
	"github.com/Shopify/sarama"
)

type Producer struct {
	producer sarama.SyncProducer
}

var (
	logger   *utils.Logger
	producer *Producer
	config   *common.Config
)

func NewProducer() *Producer {
	if producer == nil {
		producer = new(Producer)
	}

	return producer
}

func (p *Producer) Initialize() error {

	logger = utils.NewLogger()
	config = common.NewConfig()

	if config.Kafka.LogOutput {
		sarama.Logger = utils.Info
	}

	saramaConfig := sarama.NewConfig()

	saramaConfig.Producer.Retry.Max = 5
	//	config.Producer.Partitioner = sarama.NewRandomPartitioner
	//	config.Producer.RequiredAcks = sarama.WaitForAll
	saramaConfig.Producer.Return.Successes = true
	saramaConfig.ClientID = config.Kafka.ProducerClientID

	var err error

	var brokers []string
	brokers = strings.Split(config.Kafka.Brokers, ",")
	p.producer, err = sarama.NewSyncProducer(brokers, saramaConfig)
	if err != nil {
		return err
	}

	return nil
}

func (p *Producer) SyncSendMessage(message string) {

	topics := strings.Split(config.Kafka.Topics, ",")
	msg := &sarama.ProducerMessage{
		Topic:     topics[0],
		Partition: -1,
		Value:     sarama.StringEncoder(message),
	}

	_, _, err := p.producer.SendMessage(msg)
	//partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		logger.Errorf("%s error occurred.", err.Error())
	} else {
		//logger.Infof("Message was saved to partion: %d.\nMessage offset is: %d.\n", partition, offset)
	}

}

func (p *Producer) AsyncSendMessage(message string, uuidStr string) {

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt)
	//doneCh := make(chan struct{})
	//
	//msg := &sarama.ProducerMessage{
	//	Topic: "important",
	//	Partition: -1,
	//	Value: sarama.StringEncoder(message),
	//}

	//go func() {
	//	select {
	//	case p.producer.Input() <- msg:
	//		logger.Info("Produced : ", msg.Offset)
	//	case err := <-p.producer.Errors():
	//		if errRedis := redisClient.Set(uuidStr, "fail"); errRedis != nil {
	//			logger.Errorf(err.Error())
	//			return
	//		}
	//	case <-signals:
	//		doneCh <- struct{}{}
	//	}
	//}()
}

func (p *Producer) Close() {
	if err := p.producer.Close(); err != nil {
		// Should not reach here
		panic(err)
	}
}
