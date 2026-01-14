package model

import "time"

type SMSEvent struct {
	MessageID     *string `json:"messageId"`
	UserId        string  `json:"userId"`
	PhoneNumber   string  `json:"phoneNumber"`
	Status        string  `json:"status"`
	FailureReason *string `json:"failureReason,omitempty"`
	// Timestamp is a fractional unix seconds value (e.g. 1766575863.641818200)
	Timestamp float64   `json:"timestamp"`
	CreatedAt time.Time `json:"createdAt"`
}
