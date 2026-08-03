package utils

import (
	"os"
)

type Configuration struct {
	DbPath string
	Ip string
	Port string
}

func DefaultConfiguration() Configuration {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return Configuration{
		DbPath: "./db.db",
		Ip: "0.0.0.0",
		Port: port,
	}
}
