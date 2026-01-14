package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"sms-store-consumer/internal/config"
	"sms-store-consumer/internal/consumer"
	"sms-store-consumer/internal/db"
	"sms-store-consumer/internal/handler"
	"sms-store-consumer/internal/httpserver"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ No .env file found, using system env")
	}

	cfg := config.Load()

	// ---- MongoDB setup (ADD HERE) ----
	mongoClient, err := db.Connect(
		os.Getenv("MONGO_URI"),
		os.Getenv("MONGO_DB"),
		os.Getenv("MONGO_COLLECTION"),
	)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	smsHandler := handler.NewSMSHandler(mongoClient.Collection)
	// ---------------------------------

	// Kafka consumer setup
	c, err := consumer.NewKafkaConsumer(cfg)
	if err != nil {
		log.Fatalf("Failed to create consumer: %v", err)
	}

	// Subscribe to primary topic and the DQL topic (configurable via KAFKA_TOPIC_DQL).
	topics := []string{}
	if cfg.Topic != "" {
		topics = append(topics, cfg.Topic)
	}
	if cfg.TopicDQL != "" {
		topics = append(topics, cfg.TopicDQL)
	} else {
		// default DQL topic if not provided
		topics = append(topics, "sms.events.dlq")
	}

	err = c.SubscribeTopics(topics, nil)
	if err != nil {
		log.Fatalf("Failed to subscribe to topics %v: %v", topics, err)
	}

	log.Println("🚀 SMS Store Consumer started")

	// ---- HTTP server (net/http) ----
	go func() {
		httpServer := httpserver.NewServer(mongoClient.Collection)
		go httpserver.Start(httpServer)

		// if err := httpserver.Start(); err != nil {
		// 	log.Printf("HTTP server error: %v", err)
		// }
	}()
	// --------------------------------

	// Graceful shutdown handling
	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, syscall.SIGINT, syscall.SIGTERM)

	run := true
	for run {
		select {
		case sig := <-sigchan:
			log.Printf("Received signal %v, shutting down", sig)
			run = false

		default:
			msg, err := c.ReadMessage(-1)
			if err == nil {
				err = smsHandler.HandleMessage(msg.Value) // 👈 UPDATED
				if err != nil {
					log.Printf("Handler error: %v | message: %s", err, string(msg.Value))
				} else {
					c.CommitMessage(msg)
				}
			} else {
				log.Printf("Consumer error: %v", err)
			}
		}
	}

	c.Close()
}
