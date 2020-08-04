/*
 * Copyright 2020. Nuri Telecom. All Rights Reserved.
 *
 * - handler.go
 * - author: Sungyub NA <mailto: syna@nuritelecom.com>
 */

package common

type Response struct {
	Status  int    `json:"status" example:"status code" format:"int64"`
	Message string `json:"message" example:"response message" format:"string"`
}

type QueueStatus struct {
	Id   int `json:"id" example:"1" format:"int64"`
	Size int `json:"size" example:"10" format:"int64"`
}
type ResponseQueueSize struct {
	Results []QueueStatus `json:"results"`
}
