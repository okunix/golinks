package config

import (
	"fmt"
	"os"
)

func GetenvDefault(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func MustGetenv(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	panic(fmt.Sprintf("env %s must be defined", key))
}

var (
	DbAddr   = GetenvDefault("GOLINKS_DB", "golinks.db")
	HttpAddr = GetenvDefault("GOLINKS_ADDR", "0.0.0.0:80")
	HostName = GetenvDefault("GOLINKS_HOSTNAME", "http://localhost")
)
