/*
 * Copyright 2021. NURI Telecom Co., Ltd. All Rights Reserved.
 *
 * - user.go
 * - author: Sungyub NA <mailto: syna@nuritelecom.com>
 */

package model

type User struct {
	UserId          string `json:"user_id"`
	EmailAddress    string `json:"email_address"`
	EmailVerified   string `json:"email_verified"`
	Password        string `json:"password"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	CardId          string `json:"card_id"`
	CertId          string `json:"cert_id"`
	ProfileFilePath string `json:"profile_file_path"`
	Role            string `json:"role"`
	Gender          string `json:"gender"`
	Country         string `json:"country"`
	State           string `json:"state"`
	City            string `json:"city"`
	StreetAddress   string `json:"street_address"`
	DetailAddress   string `json:"detail_address"`
	PostCode        string `json:"post_code"`
	Birthday        string `json:"birthday"`
	BirthPlace      string `json:"birth_place"`
	Status          string `json:"status"`
	KycCode         string `json:"kyc_code"`
	Type            string `json:"type"`
	CompanyId       string `json:"company_id"`
	CreatorId       string `json:"creator_id"`
	CreatedTime     string `json:"created_time"`
}

func (u *User) ToArrayString() []string {
	return []string{
		u.UserId,
		u.EmailAddress,
		u.EmailVerified,
		u.Password,
		u.FirstName,
		u.LastName,
		u.CardId,
		u.CertId,
		u.ProfileFilePath,
		u.Role,
		u.Gender,
		u.Country,
		u.State,
		u.City,
		u.StreetAddress,
		u.DetailAddress,
		u.PostCode,
		u.Birthday,
		u.BirthPlace,
		u.Status,
		u.KycCode,
		u.Type,
		u.CompanyId,
		u.CreatorId,
		u.CreatedTime,
	}
}
