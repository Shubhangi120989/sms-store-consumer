package httpserver

import (
	"log"
	"net/http"
)

func Start(server *Server) error {
	log.Println("🌐 HTTP server started on port 3000")
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		log.Print("in health check")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))

	})

	http.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("READY"))
	})
	http.HandleFunc("/v1/user/", server.GetMessages)

	return http.ListenAndServe(":3000", nil)
}
