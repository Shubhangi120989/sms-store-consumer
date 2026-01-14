package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"sms-store-consumer/internal/db"

	"github.com/stretchr/testify/assert"
)

type mockCursor struct {
	results []map[string]interface{}
	errAll  error
}

func (m *mockCursor) All(ctx context.Context, val interface{}) error {
	if m.errAll != nil {
		return m.errAll
	}
	// expect val to be a pointer to a slice
	b, _ := json.Marshal(m.results)
	return json.Unmarshal(b, val)
}

func (m *mockCursor) Close(ctx context.Context) error { return nil }

type mockCollection struct {
	cursor  db.Cursor
	findErr error
}

func (m *mockCollection) InsertOne(ctx context.Context, document interface{}) (interface{}, error) {
	return nil, errors.New("not implemented")
}

func (m *mockCollection) Find(ctx context.Context, filter interface{}) (db.Cursor, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	return m.cursor, nil
}

func TestGetMessages_Success(t *testing.T) {
	results := []map[string]interface{}{{"phonenumber": "123", "message": "hi"}}
	mc := &mockCollection{cursor: &mockCursor{results: results}}
	s := NewServer(mc)

	req := httptest.NewRequest(http.MethodGet, "/v1/user/123/messages", nil)
	w := httptest.NewRecorder()

	s.GetMessages(w, req)
	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body []map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)
	assert.Equal(t, 1, len(body))
}

func TestGetMessages_BadURL(t *testing.T) {
	mc := &mockCollection{}
	s := NewServer(mc)

	req := httptest.NewRequest(http.MethodGet, "/v1/user/123/wrong", nil)
	w := httptest.NewRecorder()

	s.GetMessages(w, req)
	resp := w.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestGetMessages_FindError(t *testing.T) {
	mc := &mockCollection{findErr: errors.New("db error")}
	s := NewServer(mc)

	req := httptest.NewRequest(http.MethodGet, "/v1/user/123/messages", nil)
	w := httptest.NewRecorder()

	s.GetMessages(w, req)
	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
