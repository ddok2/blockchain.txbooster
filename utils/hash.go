/*
 * Copyright 2020. Nuri Telecom. All Rights Reserved.
 *
 * - hash.go
 * - author: Sungyub NA <mailto: syna@nuritelecom.com>
 */

package utils

import (
	"hash/fnv"
)

func hash(walletId string) (int, error) {
	h := fnv.New32a()
	if _, err := h.Write([]byte(walletId)); err != nil {
		return 0, err
	}
	return int(h.Sum32()), nil
}

func SelectQueueIndex(walletId string, queueLength int) int {
	index, err := hash(walletId)
	if err != nil {
		return -1
	}
	return index % queueLength
}
