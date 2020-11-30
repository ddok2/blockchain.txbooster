/*
 * Copyright 2020. NURI Telecom Co., Ltd. All Rights Reserved.
 *
 * - queueList.go
 * - author: Sungyub NA <mailto: syna@nuritelecom.com>
 */

package queue

import (
	"hash/fnv"

	"blockchain.txbooster/cmd/common"
)

var (
	adminWalletAddress     = "elmo"
	discardedWalletAddress = "trash"
	c                      *common.Config
)

type QueueList struct {
	list []*MessageQueue
	size int
}

func InitializeQueueList(config *common.Config) *QueueList {
	queueList := new(QueueList)
	queueList.initializeQueueList(config)
	c = config
	return queueList
}

func (q *QueueList) SelectMessageQueue(txList []string) *MessageQueue {
	if c != nil && c.Dex.AdminWalletId != "" {
		adminWalletAddress = c.Dex.AdminWalletId
		discardedWalletAddress = c.Dex.TrashWalletId
	}

	switch txList[1] {
	case RegisterMember:
		return q.list[getRegisterQueueId(q.list)]
	case TransferCoin:
		if txList[3] == adminWalletAddress ||
			txList[5] == adminWalletAddress {
			return q.list[getAdminWalletQueueId(q.list)]
		}
		if txList[5] == discardedWalletAddress {
			return q.list[getAdminWalletQueueId(q.list)]
		}
		return q.list[getTransferCoinQueueId(q.list)]

	case Payment:
		queueIndex := q.getQueueIndexByHash(txList[5])
		if queueIndex == -1 {
			return q.list[getTransferCoinQueueId(q.list)]
		}
		return q.list[queueIndex]
	}
	return nil
}

func (q *QueueList) Get() []*MessageQueue {
	return q.list
}

func (q *QueueList) initializeQueueList(config *common.Config) *QueueList {
	q.size = config.Queue.Count + 3
	q.list = make([]*MessageQueue, 0)

	for i := 0; i < q.size; i++ {
		newQueue := new(MessageQueue)
		newQueue.Initialize()
		newQueue.SetId(i)
		q.list = append(q.list, newQueue)
	}
	return q
}

func hash(walletId string) (int, error) {
	h := fnv.New32a()
	if _, err := h.Write([]byte(walletId)); err != nil {
		return 0, err
	}
	return int(h.Sum32()), nil
}

func (q QueueList) getQueueIndexByHash(walletId string) int {
	index, err := hash(walletId)
	if err != nil {
		return -1
	}
	return index % q.size
}

func getRegisterQueueId(queueList []*MessageQueue) int {
	return len(queueList) - 3
}

func getAdminWalletQueueId(queueList []*MessageQueue) int {
	return len(queueList) - 2
}

func getTransferCoinQueueId(queueList []*MessageQueue) int {
	return len(queueList) - 1
}
