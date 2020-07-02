/*
 * Copyright 2020. Nuri Telecom. All Rights Reserved.
 *
 * - hash_test.go
 * - author: Sungyub NA <mailto: syna@nuritelecom.com>
 */

package utils

import (
	"testing"
)

func TestHash(t *testing.T) {
	walletId := "elmo"

	someNumber, err := hash(walletId)

	if int(someNumber)%10 != 2 {
		t.Error(someNumber, err)
	}
}
