/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - wallet.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"net/http"
	"strings"

	"blockchain.txbooster/cmd/common"
	"blockchain.txbooster/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// @Summary Register Wallet
// @Description Registration of Wallet
// @Tags wallet
// @Accept json
// @Produce json
// @Param wallet_id body string true "Wallet ID"
// @Param balance body string true "Wallet Balance"
// @Param user_id body string true "User ID"
// @Param user_name body string true "User Name"
// @Param wallet_status body string true "Wallet status"
// @Param created body string true "Created Date (2006-01-02T15:04:05.000Z)"
// @Param token_id body string true "Token ID"
// @Param token_type body string true "Token Type"
// @Param token_name body string true "Token Name"
// @Param discount_wallet_id body string false "Wallet Address"
// @Param token_status body string false "Discount Token Status"
// @Param activity_status body string false "Discount Activity Status"
// @Param discount_rate body string false "Discount Rate"
// @Param order_date body string false "Discount Order Date (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 420 {object} common.Response "Already registered"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /wallet [post]
func createWallet(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}

	b := struct {
		WalletId         string `json:"wallet_id"`
		Balance          string `json:"balance"`
		UserId           string `json:"user_id"`
		UserName         string `json:"user_name"`
		WalletStatus     string `json:"wallet_status"`
		Created          string `json:"created"`
		CreatorId        string `json:"creator_id"`
		TokenId          string `json:"token_id"`
		TokenType        string `json:"token_type"`
		TokenName        string `json:"token_name"`
		DiscountWalletId string `json:"discount_wallet_id"`
		TokenStatus      string `json:"token_status"`
		ActivityStatus   string `json:"activity_status"`
		DiscountRate     string `json:"discount_rate"`
		OrderDate        string `json:"order_date"`
	}{}

	err := c.BindJSON(&b)
	if err != nil {
		logger.Error("[createWallet] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	created, err := utils.UtcDateStringToUnixTimeString(b.Created)
	if err != nil {
		logger.Error("[createWallet] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		uuidStr,
		constRegisterUser,
		b.WalletId,
		b.Balance,
		b.UserId,
		b.UserName,
		b.WalletStatus,
		created,
		b.CreatorId,
		b.TokenId,
		b.TokenType,
		b.TokenName,
		b.DiscountWalletId,
		b.TokenStatus,
		b.ActivityStatus,
		b.DiscountRate,
	}

	if b.OrderDate != "" {
		order, err := utils.UtcDateStringToUnixTimeString(b.OrderDate)
		if err != nil {
			logger.Error("[createWallet] - ", err.Error())
			c.Status(http.StatusBadRequest)
			return
		}
		args = append(args, order)
	} else {
		args = append(args, "")
	}

	tx := strings.Join(args, ",")

	queueList.SelectMessageQueue(args).SendMessage(tx)
	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result

	logger.Info("[createWallet] - tx : ", tx, ", resp : ", msg)

	if msg != "201" {
		res.Status = http.StatusInternalServerError
		res.Message = msg
		c.JSON(res.Status, res)
		return
	}
	c.JSON(res.Status, res)
}
