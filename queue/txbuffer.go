package queue

import "sync"

type TxBuffer struct {
	txArray []string
	rwMutex *sync.RWMutex
}

//var txBuffer *TxBuffer

func NewTxBuffer() *TxBuffer {
	//if txBuffer == nil {
	txBuffer := new(TxBuffer)
	txBuffer.rwMutex = new(sync.RWMutex)
	txBuffer.txArray = make([]string, 2, 1024)
	//}

	return txBuffer
}

func (tb *TxBuffer) Initialize(txBatchCount, maxBytesPerTx int) {
	tb.rwMutex.Lock()
	defer tb.rwMutex.Unlock()
	tb.txArray = nil
	tb.txArray = make([]string, 2, txBatchCount*maxBytesPerTx)
}

func (tb *TxBuffer) SetFirst(e string) {
	tb.rwMutex.Lock()
	defer tb.rwMutex.Unlock()
	tb.txArray[0] = e
}

func (tb *TxBuffer) Append(index int, txArr ...string) {
	tb.rwMutex.Lock()
	defer tb.rwMutex.Unlock()
	tb.txArray = append(tb.txArray[index:], txArr...)
}

func (tb *TxBuffer) Length() int {
	tb.rwMutex.Lock()
	defer tb.rwMutex.Unlock()

	return len(tb.txArray)
}

func (tb *TxBuffer) ToCopy() []string {
	tb.rwMutex.Lock()
	defer tb.rwMutex.Unlock()

	tempTxArray := make([]string, len(tb.txArray))
	copy(tempTxArray, tb.txArray)

	return tempTxArray
}
