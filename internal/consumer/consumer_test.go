package consumer

import (
	"context"
	"errors"
	"testing"

	"sms-store-consumer/internal/model"

	"github.com/stretchr/testify/assert"
)

type mockStore struct {
	saveErr error
	calls   int
}

func (m *mockStore) SaveSMS(ctx context.Context, e model.SMSEvent) error {
	m.calls++
	return m.saveErr
}

func TestProcess_SuccessAndError(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		event     model.SMSEvent
		storeErr  error
		wantErr   bool
		wantCalls int
	}{
		{"valid success", model.SMSEvent{PhoneNumber: "123"}, nil, false, 1},
		{"store error", model.SMSEvent{PhoneNumber: "123"}, errors.New("db"), true, 1},
		{"invalid event", model.SMSEvent{PhoneNumber: ""}, nil, true, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ms := &mockStore{saveErr: tc.storeErr}
			c := NewConsumer(ms)            // adapt constructor
			err := c.Process(ctx, tc.event) // adapt method
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tc.wantCalls, ms.calls)
		})
	}
}
