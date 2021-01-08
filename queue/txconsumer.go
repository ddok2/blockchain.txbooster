package queue

import (
	"bytes"
	"runtime"
	"strconv"
	"strings"
	"time"

	"blockchain.txbooster/blockchain"
	"blockchain.txbooster/cmd/common"
	"blockchain.txbooster/db"
	"blockchain.txbooster/model"
	"blockchain.txbooster/utils"
)

const (
	RegisterMember           = "1"
	TransferCoin             = "2"
	Payment                  = "4"
	BatchProcessChaincodeFnc = "batchProcess"
	BatchPaymentChaincodeFnc = "batchPayment"
)

const (
	RegisterWalletOffset = 2
	SenderWalletOffset   = 2
	ReceiverWalletOffset = 3
)

type Consumer struct {
	fSetup *blockchain.FabricSetup
	queue  *MessageQueue

	messageToFetch   int
	noMessageToFetch int

	startTime   time.Time
	curTime     time.Time
	elapsedTime int64

	txKeyRegistry *model.TxKeyRegistry
	msgCount      uint64
}

var (
	startTime     time.Time
	logger        *utils.Logger
	eventListener *utils.EventListener
	config        *common.Config
	mongoDB       *db.MongoDB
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

func (c *Consumer) Initialize(
	f *blockchain.FabricSetup,
	l *utils.Logger,
	conf *common.Config,
	e *utils.EventListener,
	queue *MessageQueue,
) error {

	// logger = utils.NewLogger()
	logger = l
	config = conf
	eventListener = e
	c.fSetup = f

	// c.txKeyRegistry = model.NewTxKeyRegistry()
	// c.txKeyRegistry.Initialize()

	c.msgCount = 0
	c.queue = queue

	return nil
}

func (c *Consumer) RunConsumer() {
	startTime = time.Now()

	batchMessageCount := 0
	txBuffer := NewTxBuffer()
	// var ready chan bool

	logger.Info("RunConsumer")

	if c.queue.id == config.Queue.Count {
		go func() {
			for {
				if msg, err := c.queue.GetMessage(); err != nil {
					time.Sleep(1 * time.Millisecond)
				} else {
					c.msgCount++
					c.aggregateTransaction(&batchMessageCount, msg, txBuffer)

				}

				if c.checkSendTransaction(&batchMessageCount) {
					c.sendTransaction(&batchMessageCount, txBuffer)
					c.startTime = time.Now()
				}
			}
		}()
	} else {
		for {
			if msg, err := c.queue.GetMessage(); err != nil {
				time.Sleep(1 * time.Millisecond)
			} else {
				c.msgCount++
				c.aggregateTransaction(&batchMessageCount, msg, txBuffer)
			}

			if c.checkSendTransaction(&batchMessageCount) {
				c.sendTransaction(&batchMessageCount, txBuffer)
				c.startTime = time.Now()
			}
		}
	}
}

const (
	TxStartIdx   = 1
	TxIdOffset   = 1
	TxArgsOffset = 2

	RegisterMemberID   = "1"
	TransferCoinID     = "2"
	GetBalanceID       = "3"
	PaymentID          = "4"
	RegisterMemberArgs = 15
	TransferCoinArgs   = 10
	GetBalanceArgs     = 2
	PaymentArgs        = 10
)

func (c *Consumer) sendTransaction(batchMessageCount *int, txBuffer *TxBuffer) {
	if *batchMessageCount <= 0 {
		return
	}
	logger.Info("sendTransaction")
	logger.Info(" QueueID : ", c.queue.id, "batchMessageCount : ", *batchMessageCount)
	txBuffer.SetFirst(strconv.Itoa(*batchMessageCount))
	logger.Info("txBuffer : ", txBuffer.txArray, "(", txBuffer.Length(), ")")

	messageCount := *batchMessageCount
	*batchMessageCount = 0

	tempTxArray := txBuffer.ToCopy()
	retry := false

	func() {
		txBuffer.Initialize(config.Batch.Count, config.Batch.MaxBytesPerTx)
		// c.txKeyRegistry.Clear()
		c.msgCount = 0
	}()

	go func() {
		// var chaincodeFnc = BatchPaymentChaincodeFnc
		// if c.queue.GetId() == config.Queue.Count {
		// 	chaincodeFnc = BatchProcessChaincodeFnc
		// }

		var chaincodeFnc = BatchProcessChaincodeFnc

		results, err := c.fSetup.Invoke(chaincodeFnc, tempTxArray)
		if err != nil {
			logger.Error("Invoke Error: ", err.Error(), tempTxArray)
			retry = true
		}

		// if retry && chaincodeFnc == BatchProcessChaincodeFnc {
		if retry {
			i := 0
			txArgsCount := 0
			idxArrayList := 0
			idx := TxStartIdx

			for idxArrayList < messageCount {
				startIdx := idx
				id := idx + TxIdOffset

				switch tempTxArray[id] {
				case RegisterMemberID:
					txArgsCount = RegisterMemberArgs
				case TransferCoinID:
					txArgsCount = TransferCoinArgs
				case GetBalanceID:
					txArgsCount = GetBalanceArgs
				}

				idx += TxArgsOffset + txArgsCount
				i = 0
				tempTx := make([]string, TxArgsOffset+txArgsCount)

				for startIdx < idx {
					tempTx[i] = tempTxArray[startIdx]
					startIdx++
					i++
				}

				tx := strings.Join(tempTx, ",")
				logger.Info("Retry tx: ", tx)
				c.queue.SendMessage(tx)
				idxArrayList++
			}

		} else {
			for i, val := range results {
				_ = i
				eventListener.Emit(val["uuid"], val["code"])
			}
		}
	}()
}

func (c *Consumer) checkSendTransaction(batchMessageCount *int) bool {

	c.elapsedTime = time.Since(c.startTime).Nanoseconds() / 1000000

	if *batchMessageCount >= config.Batch.Count || c.elapsedTime >= config.Batch.LingerMs {
		c.elapsedTime = 0
		return true
	}

	return false
}

func (c *Consumer) aggregateTransaction(batchMessageCount *int, tx string, txBuffer *TxBuffer) {
	txArr := strings.Split(tx, ",")
	*batchMessageCount++

	if *batchMessageCount == 1 {
		txBuffer.Append(1, txArr...)
	} else {
		txBuffer.Append(0, txArr...)
	}
}
