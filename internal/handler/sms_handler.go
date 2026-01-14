package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"sms-store-consumer/internal/db"
	"sms-store-consumer/internal/model"
)

type SMSHandler struct {
	Collection db.Collection
}

func NewSMSHandler(col db.Collection) *SMSHandler {
	return &SMSHandler{Collection: col}
}
func (h *SMSHandler) HandleMessage(value []byte) error {
	var event model.SMSEvent

	if err := json.Unmarshal(value, &event); err != nil {
		return err
	}

	// For now: log (later DB insert)
	var mid string
	if event.MessageID == nil {
		mid = "null"
	} else {
		mid = *event.MessageID
	}
	log.Printf("📩 SMS RECEIVED | ID=%s | To=%s  | Status=%s | Timestamp=%.9f",
		mid,
		event.PhoneNumber,
		event.Status,
		event.Timestamp,
	)

	event.CreatedAt = time.Now()
	const MAXTRIES = 3
	var err error
	// Retry up to 3 times with small backoff before returning the final error
	for attempt := 1; attempt <= MAXTRIES; attempt++ {
		_, err = h.Collection.InsertOne(context.Background(), event)
		if err == nil {
			return nil
		}
		log.Printf("Insert attempt %d failed: %v", attempt, err)
		if attempt < 3 {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
	}
	return fmt.Errorf("failed to insert event after 3 attempts: %w", err)
}
