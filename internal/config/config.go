package config

import "os"

type Config struct {
	BootstrapServers string
	Username         string
	Password         string
	Topic            string
	TopicDQL         string
	GroupID          string
}

func Load() Config {
	return Config{
		BootstrapServers: os.Getenv("KAFKA_BOOTSTRAP_SERVERS"),
		Username:         os.Getenv("KAFKA_API_KEY"),
		Password:         os.Getenv("KAFKA_API_SECRET"),
		Topic:            os.Getenv("KAFKA_TOPIC"),
		TopicDQL:         os.Getenv("KAFKA_TOPIC_DQL"),
		GroupID:          os.Getenv("KAFKA_GROUP_ID"),
	}
}
