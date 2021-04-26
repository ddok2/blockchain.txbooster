/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - transaction.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"blockchain.txbooster/cmd/common"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// @Summary Transfer Coin
// @Description Transfer coin from sender account to receiver account
// @Tags trade
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param txFlag body integer true "1 : TxRemittanceW2W, 2: TxSellToken, 3: TxSellElmo, 4: TxChargeHes, 6: TxRemittanceW2C, 7: TxRemittanceC2W, 8: TxRemittanceC2C, 9:CashOut"
// @Param txTime body string true "Transaction time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 422 {object} common.Response "Invalid argument"
// @Failure 430 {object} common.Response "Sender account not found"
// @Failure 431 {object} common.Response "Sender account frozen"
// @Failure 432 {object} common.Response "Sender account insufficient balance"
// @Failure 433 {object} common.Response "Receiver account not found"
// @Failure 434 {object} common.Response "Receiver account frozen"
// @Failure 440 {object} common.Response "One time transfer limit error"
// @Failure 441 {object} common.Response "One day transfer limit error"
// @Failure 442 {object} common.Response "Custom one time transfer limit error"
// @Failure 443 {object} common.Response "Custom one day transfer limit error"
// @Failure 444 {object} common.Response "Receiver wallet limit error"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 460 {object} common.Response "Incorrect sender balance"
// @Failure 461 {object} common.Response "Incorrect receiver balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /trade [post]
func transferCoin(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}

	adminWalletId := config.Dex.AdminWalletId
	if adminWalletId == "" {
		adminWalletId = "elmo"
	}

	body := struct {
		TxID                  string `json:"txID"`
		SenderWalletAddress   string `json:"senderWalletAddress"`
		SenderBalance         string `json:"senderBalance"`
		ReceiverWalletAddress string `json:"receiverWalletAddress"`
		ReceiverBalance       string `json:"receiverBalance"`
		Amount                string `json:"amount"`
		Fee                   string `json:"fee"`
		TxFlag                string `json:"txFlag"`
		TxTime                string `json:"txTime"`
		FeeToGo               string `json:"feeToGo"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[transferCoin] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	if body.FeeToGo == "" {
		body.FeeToGo = adminWalletId
	}

	args := []string{
		uuidStr,
		constTransferCoin,
		body.TxID,
		body.SenderWalletAddress,
		body.SenderBalance,
		body.ReceiverWalletAddress,
		body.ReceiverBalance,
		body.Amount,
		body.Fee,
		body.TxFlag,
		body.TxTime,
		body.FeeToGo,
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments."
			c.JSON(res.Status, res)
			return
		}
	}

	tx := strings.Join(args, ",")

	// queueList[len(queueList)-1].SendMessage(tx)
	queueList.SelectMessageQueue(args).SendMessage(tx)
	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result
	logger.Info("[transferCoin] - tx : ", tx, ", resp : ", msg)
	if msg != "200" {
		res.Status = http.StatusInternalServerError
		res.Message = msg
		c.JSON(res.Status, res)
		return
	}

	c.JSON(res.Status, res)
}

// @Summary Payment
// @Description payment
// @Tags payment
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param txFlag body integer true "1 : TxRemittanceW2W, 2: TxSellToken, 3: TxSellElmo, 4: TxChargeHes, 6: TxRemittanceW2C, 7: TxRemittanceC2W, 8: TxRemittanceC2C, 9:CashOut"
// @Param txTime body string true "Transaction time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 422 {object} common.Response "Invalid argument"
// @Failure 430 {object} common.Response "Sender account not found"
// @Failure 431 {object} common.Response "Sender account frozen"
// @Failure 432 {object} common.Response "Sender account insufficient balance"
// @Failure 433 {object} common.Response "Receiver account not found"
// @Failure 434 {object} common.Response "Receiver account frozen"
// @Failure 440 {object} common.Response "One time transfer limit error"
// @Failure 441 {object} common.Response "One day transfer limit error"
// @Failure 442 {object} common.Response "Custom one time transfer limit error"
// @Failure 443 {object} common.Response "Custom one day transfer limit error"
// @Failure 444 {object} common.Response "Receiver wallet limit error"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 460 {object} common.Response "Incorrect sender balance"
// @Failure 461 {object} common.Response "Incorrect receiver balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /payment [post]
func payment(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	adminWalletId := config.Dex.AdminWalletId
	if adminWalletId == "" {
		adminWalletId = "elmo"
	}
	body := struct {
		TxID                  string `json:"txID"`
		SenderWalletAddress   string `json:"senderWalletAddress"`
		SenderBalance         string `json:"senderBalance"`
		ReceiverWalletAddress string `json:"receiverWalletAddress"`
		ReceiverBalance       string `json:"receiverBalance"`
		Amount                string `json:"amount"`
		Fee                   string `json:"fee"`
		TxFlag                string `json:"txFlag"`
		TxTime                string `json:"txTime"`
		FeeToGo               string `json:"feeToGo"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[payment] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	if body.FeeToGo == "" {
		body.FeeToGo = adminWalletId
	}
	args := []string{
		uuidStr,
		contPayment,
		body.TxID,
		body.SenderWalletAddress,
		body.SenderBalance,
		body.ReceiverWalletAddress,
		body.ReceiverBalance,
		body.Amount,
		body.Fee,
		body.TxFlag,
		body.TxTime,
		body.FeeToGo,
	}
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting 10 arguments"
			c.JSON(res.Status, res)
			return
		}
	}

	tx := strings.Join(args, ",")

	// queueIndex := utils.SelectQueueIndex(args[5], len(queueList))
	// queueList[queueIndex].SendMessage(tx)
	queueList.SelectMessageQueue(args).SendMessage(tx)
	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result
	logger.Info("[payment] - tx : ", tx, ", resp : ", msg)
	if msg != "200" {
		res.Status = http.StatusInternalServerError
		res.Message = msg
		c.JSON(res.Status, res)
		return
	}
	c.JSON(res.Status, res)
}

// @Summary Rollback
// @Description Rollback
// @Tags trade
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param feeToGo body string true "Fee To Go(Admin Account/Wallet Address)"
// @Param txFlag body integer true "Must valued to 5, 5 means TxRollback"
// @Param txTime body string true "Transaction time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /trade/rollback [post]
func rollback(c *gin.Context) {
	res := common.Response{
		Status: http.StatusOK,
	}
	adminWalletId := config.Dex.AdminWalletId
	if adminWalletId == "" {
		adminWalletId = "elmo"
	}
	body := struct {
		TxID                  string `json:"txID"`
		SenderWalletAddress   string `json:"senderWalletAddress"`
		SenderBalance         string `json:"senderBalance"`
		ReceiverWalletAddress string `json:"receiverWalletAddress"`
		ReceiverBalance       string `json:"receiverBalance"`
		Amount                string `json:"amount"`
		Fee                   string `json:"fee"`
		TxFlag                string `json:"txFlag"`
		TxTime                string `json:"txTime"`
		FeeToGo               string `json:"feeToGo"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[payment] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	if body.FeeToGo == "" {
		body.FeeToGo = adminWalletId
	}
	args := []string{
		body.TxID,
		body.SenderWalletAddress,
		body.ReceiverWalletAddress,
		body.Amount,
		body.Fee,
		"5",
		body.TxTime,
		body.FeeToGo,
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message =
				fmt.Sprintf(
					"Incorrect arguments. Expecting %d aruguments.", len(args))
			c.JSON(res.Status, res.Message)
			return
		}
	}

	response, err := fSetup.SingleInvoke("rollback", args)
	if err != nil {
		logger.Error(err.Error())
		res.Status = http.StatusInternalServerError
		res.Message = err.Error()
		c.JSON(res.Status, res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", args, response)

	resJson := &gin.H{}
	if response != "" {
		err = json.Unmarshal([]byte(response), resJson)
		if err != nil {
			logger.Error(err.Error())
			res.Status = http.StatusInternalServerError
			res.Message = err.Error()
			c.JSON(res.Status, res)
			return
		}
	}
	c.JSON(res.Status, res)
	return
}
