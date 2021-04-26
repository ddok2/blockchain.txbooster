/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - kiosk.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"encoding/json"
	"net/http"

	"blockchain.txbooster/model"

	"github.com/gin-gonic/gin"
)

// @Summary Create Kiosk
// @Description Create Kiosk
// @Tags kiosk
// @Accept json
// @Produce json
// @Param kiosk_id body string true "Kiosk ID"
// @Param model_id body string true "Model ID"
// @Param controller_id body string true "Controller ID"
// @Param status body string true "Kiosk Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param status_date body string true "Status Date (2006-01-02)"
// @Success 201 {object} model.Kiosk "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk [post]
func createKiosk(c *gin.Context) {
	body := new(model.Kiosk)

	err := c.BindJSON(body)
	if err != nil {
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

	logger.Infof("[createKiosk] req: %v", raw)

	res, err := fSetup.SingleInvoke("createKiosk", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[createKiosk] res: %v", res)

	resJson := &model.KioskResponse{}
	err = json.Unmarshal([]byte(res), resJson)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusCreated, res)
		return
	}
	c.JSON(http.StatusCreated, resJson)
}

// @Summary Update Kiosk
// @Description Update Kiosk
// @Tags kiosk
// @Accept json
// @Produce json
// @Param kiosk_id body string true "Kiosk ID"
// @Param model_id body string true "Model ID"
// @Param controller_id body string true "Controller ID"
// @Param status body string true "Kiosk Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param status_date body string true "Status Date (2006-01-02)"
// @Success 201 {object} model.Kiosk "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk [put]
func updateKiosk(c *gin.Context) {
	body := &model.Kiosk{}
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

	logger.Infof("[updateKiosk] req: %v", raw)

	res, err := fSetup.SingleInvoke("updateKiosk", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}
	logger.Infof("[updateKiosk] res: %v", res)

	resJson := &model.KioskResponse{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusOK, resJson)
}
