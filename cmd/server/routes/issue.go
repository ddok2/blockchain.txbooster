/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - issue.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Issue Coin
// @Description Issue Coin
// @Tags issue
// @Accept json
// @Produce  json
// @Param txID body string true "Transaction ID"
// @Param walletAddress body string true "Target Wallet address"
// @Param amount body string true "Amount"
// @Param balance body string true "Balance"
// @Param txTime query string true "transaction time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 4 arguments"
// @Failure 421 {object} common.Response "Retrieve error"
// @Failure 436 {object} common.Response "Account not found"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 462 {object} common.Response "Incorrect balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /issue [post]
func issueCoin(c *gin.Context) {
	body := struct {
		TxID          string `json:"txID"`
		WalletAddress string `json:"walletAddress"`
		Amount        string `json:"amount"`
		Balance       string `json:"balance"`
		TxTime        string `json:"txTime"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		body.TxID,
		body.WalletAddress,
		body.Amount,
		body.Balance,
		body.TxTime,
	}
	res := map[string]interface{}{
		"status":  200,
		"message": "",
	}

	for _, arg := range args {
		if arg == "" {
			res["status"] = http.StatusBadRequest
			res["message"] = "Incorrect arguments. Expecting 5 arguments"
			c.JSON(res["status"].(int), res)
			return
		}
	}

	response, err := fSetup.SingleInvoke("issueCoin", args)
	if err != nil {
		logger.Error(err.Error())
		res["status"] = http.StatusInternalServerError
		res["message"] = err.Error()
		c.JSON(res["status"].(int), res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", args, response)

	resJson := &gin.H{}
	if response != "" {
		err = json.Unmarshal([]byte(response), resJson)
		if err != nil {
			logger.Error(err.Error())
			res["status"] = http.StatusInternalServerError
			res["message"] = err.Error()
			c.JSON(res["status"].(int), res)
			return
		}
	}
	c.JSON(http.StatusOK, resJson)
}
