/*
 * Copyright 2020. NURI Telecom Co., Ltd. All Rights Reserved.
 *
 * - queueList_test.go
 * - author: Sungyub NA <mailto: syna@nuritelecom.com>
 */

package queue

import (
	"testing"

	"blockchain.txbooster/cmd/common"
)

func TestHash(t *testing.T) {
	walletId := "elmo"

	someNumber, err := hash(walletId)
	if err != nil {
		t.Error(err.Error())
	}

	want := someNumber % 12

	_config := common.NewConfig()
	_config.Queue.Count = 10
	list := InitializeQueueList(_config)

	got := list.getQueueIndexByHash(walletId)

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestInitializeQueueList(t *testing.T) {
	_config := common.NewConfig()
	_config.Queue.Count = 10

	list := InitializeQueueList(_config)

	if len(list.list) != 12 {
		t.Error(list.list)
	}
}
