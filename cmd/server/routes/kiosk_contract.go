/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - kiosk_contract.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"encoding/json"
	"net/http"

	"blockchain.txbooster/model"

	"github.com/gin-gonic/gin"
)

// @Summary Create Kiosk Contract
// @Description Create Kiosk Contract
// @Tags kiosk
// @Accept json
// @Produce json
// @Param contract_code body string true "Kiosk Contract Code"
// @Param kiosk_id body string true "Kiosk ID"
// @Param region body string false "Region"
// @Param file_name body string false "File Name"
// @Param file_path body string false "File Path"
// @Param commission body string false "Commission"
// @Param sale_price body string false "Sale Price"
// @Param sale_date body string false "Sale Date"
// @Param owner_id body string false "Owner ID"
// @Param owner_name body string false "Owner Name"
// @Param owner_phone_no body string false "Owner Phone Number"
// @Param owner_wallet_id body string false "Owner Wallet ID"
// @Param operator_id body string false "Operator ID"
// @Param operator_name body string false "Operator Name"
// @Param operator_phone_no body string false "Operator Phone Number"
// @Param operator_wallet_id body string false "Operator Wallet ID"
// @Param type body string true "Kiosk Contract Type"
// @Param status body string true "Kiosk Contract Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param creator_id body string false "Creator ID"
// @Param creator_name body string false "Creator Name"
// @Param updated body string true "Update Date (2006-01-02T15:04:05.000Z)"
// @Param updater_id body string false "Updater ID"
// @Param updater_name body string false "Updater Name"
// @Param reason body string true "Update Reason"
// @Success 201 {object} model.KioskContract "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk/contract [post]
func createKioskContract(c *gin.Context) {
	body := &model.KioskContract{}
	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	raw, err := body.ToArrayRawString()
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return

	}
	logger.Infof("[createKioskContract] req: %v", raw)

	res, err := fSetup.SingleInvoke("createKioskContract", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}
	logger.Infof("[createKioskContract] res: %v", res)

	resJson := &model.KioskContractResponse{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusCreated, resJson)
}

// @Summary Update Kiosk Contract
// @Description Update Kiosk Contract
// @Tags kiosk
// @Accept json
// @Produce json
// @Param contract_code body string true "Kiosk Contract Code"
// @Param kiosk_id body string true "Kiosk ID"
// @Param region body string false "Region"
// @Param file_name body string false "File Name"
// @Param file_path body string false "File Path"
// @Param commission body string false "Commission"
// @Param sale_price body string false "Sale Price"
// @Param sale_date body string false "Sale Date"
// @Param owner_id body string false "Owner ID"
// @Param owner_name body string false "Owner Name"
// @Param owner_phone_no body string false "Owner Phone Number"
// @Param owner_wallet_id body string false "Owner Wallet ID"
// @Param operator_id body string false "Operator ID"
// @Param operator_name body string false "Operator Name"
// @Param operator_phone_no body string false "Operator Phone Number"
// @Param operator_wallet_id body string false "Operator Wallet ID"
// @Param type body string true "Kiosk Contract Type"
// @Param status body string true "Kiosk Contract Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param creator_id body string false "Creator ID"
// @Param creator_name body string false "Creator Name"
// @Param updated body string true "Update Date (2006-01-02T15:04:05.000Z)"
// @Param updater_id body string false "Updater ID"
// @Param updater_name body string false "Updater Name"
// @Param reason body string true "Update Reason"
// @Success 200 {object} model.KioskContract "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk/contract [put]
func updateKioskContract(c *gin.Context) {
	body := &model.KioskContract{}
	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.Status(http.StatusBadRequest)
		return
	}
	raw, err := body.ToArrayRawString()
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return

	}
	logger.Infof("[updateKioskContract] req: %v", raw)

	res, err := fSetup.SingleInvoke("updateKioskContract", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}
	logger.Infof("[updateKioskContract] res: %v", res)

	resJson := &model.KioskContractResponse{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusOK, resJson)
}
