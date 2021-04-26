/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - discount_token.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"net/http"
	"strconv"
	"strings"

	"blockchain.txbooster/utils"

	"github.com/gin-gonic/gin"
)

// @Summary Issue Discount Token
// @Description Issue Discount Token
// @Tags discount
// @Accept json
// @Produce json
// @Param tx_id body string true "Transaction ID"
// @Param token_id body string true "Token ID"
// @Param issuer_id body string true "Issuer Wallet ID"
// @Param amount body string true "Amount"
// @Param maturity_date body string true "Maturity date"
// @Param discount_rate body string true "Discount Token Rate"
// @Param dt_wallet_id body string true "Discount Wallet ID"
// @Param tx_time body string false "Transaction Time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /discount/issue [post]
func issueDiscountToken(c *gin.Context) {
	b := struct {
		TxId         string `json:"tx_id"`
		TokenId      string `json:"token_id"`
		IssuerId     string `json:"issuer_id"`
		Amount       string `json:"amount"`
		MaturityDate string `json:"maturity_date"`
		DiscountRate string `json:"discount_rate"`
		DtWalletId   string `json:"dt_wallet_id"`
		TxTime       string `json:"tx_time"`
	}{}

	err := c.BindJSON(&b)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	maturityDate, err := utils.UtcDateStringToUnixTimeString(b.MaturityDate)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	txTime, err := utils.UtcDateStringToUnixTimeString(b.TxTime)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		b.TxId,
		b.TokenId,
		b.IssuerId,
		b.Amount,
		maturityDate,
		b.DiscountRate,
		b.DtWalletId,
		txTime,
	}

	for _, arg := range args {
		if arg == "" {
			c.Status(http.StatusBadRequest)
			return
		}
	}

	tx := strings.Join(args, ",")

	response, err := fSetup.SingleInvoke("issueDiscountToken", args)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": response, "message": err.Error()})
		return
	}

	logger.Info("tx : ", tx, "resp : ", response)

	if response == "200" {
		logger.Info("issueDiscountToken response : ", response)
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
		return
	}
	code, _ := strconv.Atoi(response)
	c.JSON(code, gin.H{"status": response, "message": "error"})
}

// @Summary Order Discount Token
// @Description Order Discount Token
// @Tags discount
// @Accept json
// @Produce json
// @Param tx_id body string true "Transaction ID"
// @Param buyer_wallet_address body string true "Buyer Wallet ID"
// @Param buyer_balance body string true "Buyer Balance"
// @Param buyer_dt_wallet_id body string true "Buyer Discount Wallet ID"
// @Param buyer_dt_wallet_balance body string true "Buyer Discount Balance"
// @Param seller_wallet_address body string true "Seller Wallet ID"
// @Param seller_balance body string true "Seller Balance"
// @Param seller_dt_wallet_id body string true "Seller Discount Wallet ID"
// @Param seller_dt_wallet_balance body string true "Seller Discount Wallet Balance"
// @Param token_id body string true "Token ID"
// @Param amount body string true "Amount"
// @Param discount_rate body string true "Discount Token Rate"
// @Param fee body string true "Fee"
// @Param payment_method body string true "Payment Method"
// @Param price body string true "Price"
// @Param tx_time body string false "Transaction Time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /discount/order [post]
func orderDiscountToken(c *gin.Context) {
	b := struct {
		TxId                  string `json:"tx_id"`
		BuyerWalletAddress    string `json:"buyer_wallet_address"`
		BuyerBalance          string `json:"buyer_balance"`
		BuyerDTWalletID       string `json:"buyer_dt_wallet_id"`
		BuyerDTWalletBalance  string `json:"buyer_dt_wallet_balance"`
		SellerWalletAddress   string `json:"seller_wallet_address"`
		SellerBalance         string `json:"seller_balance"`
		SellerDTWalletID      string `json:"seller_dt_wallet_id"`
		SellerDTWalletBalance string `json:"seller_dt_wallet_balance"`
		TokenID               string `json:"token_id"`
		Amount                string `json:"amount"`
		DiscountRate          string `json:"discount_rate"`
		Fee                   string `json:"fee"`
		PaymentMethod         string `json:"payment_method"`
		Price                 string `json:"price"`
		TxTime                string `json:"tx_time"`
	}{}

	err := c.BindJSON(&b)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	txTime, err := utils.UtcDateStringToUnixTimeString(b.TxTime)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		b.TxId,
		b.BuyerWalletAddress,
		b.BuyerBalance,
		b.BuyerDTWalletID,
		b.BuyerDTWalletBalance,
		b.SellerWalletAddress,
		b.SellerBalance,
		b.SellerDTWalletID,
		b.SellerDTWalletBalance,
		b.TokenID,
		b.Amount,
		b.DiscountRate,
		b.Fee,
		b.PaymentMethod,
		b.Price,
		txTime,
	}

	for _, arg := range args {
		if arg == "" {
			c.Status(http.StatusBadRequest)
			return
		}
	}

	tx := strings.Join(args, ",")

	response, err := fSetup.SingleInvoke("orderDiscountToken", args)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": response, "message": err.Error()})
		return
	}

	logger.Info("tx : ", tx, "resp : ", response)

	if response == "200" {
		logger.Info("orderDiscountToken response : ", response)
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
		return
	}
	code, _ := strconv.Atoi(response)
	c.JSON(code, gin.H{"status": response, "message": "error"})
}
