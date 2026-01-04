package config

import (
	"fmt"
	"os"
	"strconv"
)

func getEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic("environment variable " + key + " is not set")
	}
	return val
}

func getEnvInt(key string) (int, error) {
	val := os.Getenv(key)
	i, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("env %s must be integer, got %q", key, val)
	}
	return i, nil
}
