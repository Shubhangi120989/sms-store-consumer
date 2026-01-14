package httpserver

import (
	"context"
	"encoding/json"
	"net/http"

	"strings"

	"log"

	"net/url"

	"go.mongodb.org/mongo-driver/bson"

	"sms-store-consumer/internal/db"
)

type Server struct {
	Collection db.Collection
}

func NewServer(col db.Collection) *Server {
	return &Server{Collection: col}
}

func (s *Server) GetMessages(w http.ResponseWriter, r *http.Request) {
	// Expected path:
	// /v1/user/{phoneNumber}/messages

	path := strings.TrimPrefix(r.URL.Path, "/v1/user/")
	parts := strings.Split(path, "/")

	// Validation
	if len(parts) != 2 || parts[1] != "messages" {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	phoneNumber, err := url.PathUnescape(parts[0])
	if err != nil {
		http.Error(w, "Invalid phone number", http.StatusBadRequest)
		return
	}

	log.Printf("Phone number from URL: [%s]", phoneNumber)

	filter := bson.M{"phonenumber": phoneNumber}

	cursor, err := s.Collection.Find(context.Background(), filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(context.Background())

	var results []bson.M
	if err := cursor.All(context.Background(), &results); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
