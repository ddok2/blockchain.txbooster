/*
 * Copyright 2021. NuriFlex Co., Ltd. All Rights Reserved.
 *
 * - user.go
 * - author: Sungyub NA <mailto: syna@nuriflex.co.kr>
 */

package routes

import (
	"encoding/json"
	"net/http"

	"blockchain.txbooster/model"

	"github.com/gin-gonic/gin"
)

// @Summary Create User
// @Description Create User
// @Tags user
// @Accept json
// @Produce json
// @Param user_id body string true "User ID"
// @Param email_address body string true "Email Address"
// @Param email_verified body string true "Email Verified"
// @Param password body string true "Password"
// @Param first_name body string false "First Name"
// @Param last_name body string false "Last Name"
// @Param card_id body string false "Card ID"
// @Param cert_id body string false "Cert ID"
// @Param profile_file_path body string false "Profile File Path"
// @Param role body string false "Role"
// @Param gender body string false "Gender"
// @Param country body string false "Country"
// @Param state body string false "State"
// @Param city body string false "City"
// @Param street_address body string false "Street Address"
// @Param detail_address body string false "Detail Address"
// @Param post_code body string false "Post Code"
// @Param birthday body string false "Birthday"
// @Param birth_place body string false "Birth Place"
// @Param status body string false "Status"
// @Param kyc_code body string false "KYC Code"
// @Param type body string false "Type"
// @Param company_id body string false "Company ID"
// @Param creator_id body string false "Creator ID"
// @Param created_time body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Success 201 {object} model.User "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /user [post]
func createUser(c *gin.Context) {
	body := &model.User{}

	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return
	}

	raw := body.ToArrayString()
	logger.Infof("[createUser] req: %v", raw)

	res, err := fSetup.SingleInvoke("createUser", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[createUser] res: %v", res)

	resJson := &model.User{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusCreated, res)
		return
	}
	c.JSON(http.StatusCreated, resJson)
}

// @Summary Update User
// @Description Update User
// @Tags user
// @Accept json
// @Produce json
// @Param user_id body string true "User ID"
// @Param email_address body string true "Email Address"
// @Param email_verified body string true "Email Verified"
// @Param password body string true "Password"
// @Param first_name body string false "First Name"
// @Param last_name body string false "Last Name"
// @Param card_id body string false "Card ID"
// @Param cert_id body string false "Cert ID"
// @Param profile_file_path body string false "Profile File Path"
// @Param role body string false "Role"
// @Param gender body string false "Gender"
// @Param country body string false "Country"
// @Param state body string false "State"
// @Param city body string false "City"
// @Param street_address body string false "Street Address"
// @Param detail_address body string false "Detail Address"
// @Param post_code body string false "Post Code"
// @Param birthday body string false "Birthday"
// @Param birth_place body string false "Birth Place"
// @Param status body string false "Status"
// @Param kyc_code body string false "KYC Code"
// @Param type body string false "Type"
// @Param company_id body string false "Company ID"
// @Param creator_id body string false "Creator ID"
// @Param created_time body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Success 201 {object} model.User "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /user [put]
func updateUser(c *gin.Context) {
	body := &model.User{}
	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return
	}

	raw := body.ToArrayString()
	logger.Infof("[updateUser] req: %v", raw)

	res, err := fSetup.SingleInvoke("updateUser", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[updateUser] res: %v", res)

	resJson := &model.User{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusOK, resJson)
}
