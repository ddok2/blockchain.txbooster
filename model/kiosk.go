/*
 * Copyright 2021. NURI Telecom Co., Ltd. All Rights Reserved.
 *
 * - kiosk.go
 * - author: Sungyub NA <mailto: syna@nuritelecom.com>
 */

package model

import "blockchain.txbooster/utils"

type Kiosk struct {
	KioskId      string `json:"kiosk_id"`
	ModelId      string `json:"model_id"`
	ControllerId string `json:"controller_id"`
	Status       string `json:"status"`
	Created      string `json:"created"`
	StatusDate   string `json:"status_date"`
}

type KioskResponse struct {
	KioskId      string `json:"kiosk_id"`
	ModelId      string `json:"model_id"`
	ControllerId string `json:"controller_id"`
	Status       string `json:"status"`
	Created      int64  `json:"created"`
	StatusDate   string `json:"status_date"`
}

func (k *Kiosk) ToArrayRawString() ([]string, error) {
	created, err := utils.UtcDateStringToUnixTimeString(k.Created)
	if err != nil {
		return nil, err
	}
	return []string{
		k.KioskId,
		k.ModelId,
		k.ControllerId,
		k.Status,
		created,
		k.StatusDate,
	}, nil
}

type KioskContract struct {
	ContractCode     string `json:"contract_code"`
	KioskId          string `json:"kiosk_id"`
	Region           string `json:"region"`
	FileName         string `json:"file_name"`
	FilePath         string `json:"file_path"`
	Commission       string `json:"commission"`
	SalePrice        string `json:"sale_price"`
	SaleDate         string `json:"sale_date"`
	OwnerId          string `json:"owner_id"`
	OwnerName        string `json:"owner_name"`
	OwnerPhoneNo     string `json:"owner_phone_no"`
	OwnerWalletId    string `json:"owner_wallet_id"`
	OperatorId       string `json:"operator_id"`
	OperatorName     string `json:"operator_name"`
	OperatorPhoneNo  string `json:"operator_phone_no"`
	OperatorWalletId string `json:"operator_wallet_id"`
	Type             string `json:"type"`
	Status           string `json:"status"`
	Created          string `json:"created"`
	CreatorId        string `json:"creator_id"`
	CreatorName      string `json:"creator_name"`
	Updated          string `json:"updated"`
	UpdaterId        string `json:"updater_id"`
	UpdaterName      string `json:"updater_name"`
	Reason           string `json:"reason"`
}

func (kc *KioskContract) ToArrayRawString() ([]string, error) {
	created, err := utils.UtcDateStringToUnixTimeString(kc.Created)
	if err != nil {
		return nil, err
	}
	updated, err := utils.UtcDateStringToUnixTimeString(kc.Updated)
	if err != nil {
		return nil, err
	}
	return []string{
		kc.ContractCode,
		kc.KioskId,
		kc.Region,
		kc.FileName,
		kc.FilePath,
		kc.Commission,
		kc.SalePrice,
		kc.SaleDate,
		kc.OwnerId,
		kc.OwnerName,
		kc.OwnerPhoneNo,
		kc.OwnerWalletId,
		kc.OperatorId,
		kc.OperatorName,
		kc.OperatorPhoneNo,
		kc.OperatorWalletId,
		kc.Type,
		kc.Status,
		created,
		kc.CreatorId,
		kc.CreatorName,
		updated,
		kc.UpdaterId,
		kc.UpdaterName,
		kc.Reason,
	}, nil
}

type KioskContractResponse struct {
	ContractCode     string  `json:"contract_code"`
	KioskId          string  `json:"kiosk_id"`
	Region           string  `json:"region"`
	FileName         string  `json:"file_name"`
	FilePath         string  `json:"file_path"`
	Commission       string  `json:"commission"`
	SalePrice        float64 `json:"sale_price"`
	SaleDate         string  `json:"sale_date"`
	OwnerId          string  `json:"owner_id"`
	OwnerName        string  `json:"owner_name"`
	OwnerPhoneNo     string  `json:"owner_phone_no"`
	OwnerWalletId    string  `json:"owner_wallet_id"`
	OperatorId       string  `json:"operator_id"`
	OperatorName     string  `json:"operator_name"`
	OperatorPhoneNo  string  `json:"operator_phone_no"`
	OperatorWalletId string  `json:"operator_wallet_id"`
	Type             string  `json:"type"`
	Status           string  `json:"status"`
	Created          int64   `json:"created"`
	CreatorId        string  `json:"creator_id"`
	CreatorName      string  `json:"creator_name"`
	Updated          int64   `json:"updated"`
	UpdaterId        string  `json:"updater_id"`
	UpdaterName      string  `json:"updater_name"`
	Reason           string  `json:"reason"`
}
