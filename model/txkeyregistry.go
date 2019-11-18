package model

import "sync"

type TxKeyRegistry struct {
	rwMutex  *sync.RWMutex
	registry map[string]string
}

var txKeyRegistry *TxKeyRegistry

func NewTxKeyRegistry() *TxKeyRegistry {
	return new(TxKeyRegistry)
}

func (txkr *TxKeyRegistry) Initialize() {
	txKeyRegistry = NewTxKeyRegistry()
	txkr.rwMutex = new(sync.RWMutex)
	txkr.registry = make(map[string]string)
}

func (txkr *TxKeyRegistry) Set(txKey string, txValue string) bool {
	txkr.rwMutex.Lock()
	defer txkr.rwMutex.Unlock()
	if _, ok := txkr.registry[txKey]; ok {
		return false
	}

	txkr.registry[txKey] = txValue

	return true
}

func (txkr *TxKeyRegistry) Get(txKey string) string {
	txkr.rwMutex.Lock()
	defer txkr.rwMutex.Unlock()
	if _, ok := txkr.registry[txKey]; ok {
		return txkr.registry[txKey]
	}

	return ""
}

func (txkr *TxKeyRegistry) Remove(key string) {
	txkr.rwMutex.Lock()
	defer txkr.rwMutex.Unlock()

	delete(txkr.registry, key)
}

func (txkr *TxKeyRegistry) Clear() {
	txkr.rwMutex.Lock()
	defer txkr.rwMutex.Unlock()
	for k := range txkr.registry {
		delete(txkr.registry, k)
	}
}
