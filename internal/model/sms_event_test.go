package model

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSMSEvent_JSONRoundtrip(t *testing.T) {
	ev := SMSEvent{
		UserId:      "u1",
		PhoneNumber: "123",
		Status:      "SENT",
		Timestamp:   123.456,
	}

	b, err := json.Marshal(ev)
	assert.NoError(t, err)

	var got SMSEvent
	err = json.Unmarshal(b, &got)
	assert.NoError(t, err)

	assert.Equal(t, ev.UserId, got.UserId)
	assert.Equal(t, ev.PhoneNumber, got.PhoneNumber)
	assert.Equal(t, ev.Status, got.Status)
	assert.Equal(t, ev.Timestamp, got.Timestamp)
}
