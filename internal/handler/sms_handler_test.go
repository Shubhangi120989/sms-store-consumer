package handler

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"sms-store-consumer/internal/db"
	"sms-store-consumer/internal/model"

	"github.com/stretchr/testify/assert"
)

type mockCollection struct {
	insertErrs []error
	calls      int
}

func (m *mockCollection) InsertOne(ctx context.Context, document interface{}) (interface{}, error) {
	m.calls++
	if len(m.insertErrs) >= m.calls {
		return nil, m.insertErrs[m.calls-1]
	}
	return nil, nil
}

func (m *mockCollection) Find(ctx context.Context, filter interface{}) (db.Cursor, error) {
	return nil, errors.New("not implemented")
}

func TestHandleMessage_Success(t *testing.T) {
	mc := &mockCollection{}
	h := NewSMSHandler(mc)

	ev := model.SMSEvent{UserId: "u1", PhoneNumber: "123", Status: "SENT", Timestamp: float64(time.Now().Unix())}
	b, _ := json.Marshal(ev)

	err := h.HandleMessage(b)
	assert.NoError(t, err)
	assert.Equal(t, 1, mc.calls)
}

func TestHandleMessage_RetryThenSuccess(t *testing.T) {
	mc := &mockCollection{insertErrs: []error{errors.New("err1"), nil}}
	h := NewSMSHandler(mc)

	ev := model.SMSEvent{UserId: "u1", PhoneNumber: "123", Status: "SENT", Timestamp: float64(time.Now().Unix())}
	b, _ := json.Marshal(ev)

	err := h.HandleMessage(b)
	assert.NoError(t, err)
	assert.Equal(t, 2, mc.calls)
}

func TestHandleMessage_FailAfterRetries(t *testing.T) {
	mc := &mockCollection{insertErrs: []error{errors.New("a"), errors.New("b"), errors.New("c")}}
	h := NewSMSHandler(mc)

	ev := model.SMSEvent{UserId: "u1", PhoneNumber: "123", Status: "SENT", Timestamp: float64(time.Now().Unix())}
	b, _ := json.Marshal(ev)

	err := h.HandleMessage(b)
	assert.Error(t, err)
	assert.Equal(t, 3, mc.calls)
}
