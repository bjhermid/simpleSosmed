package env

import (
	"os"
	"strconv"
)

func GetString (key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok{
		return val
	}
	return fallback
}

// for int
func GetInt (key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok{
		i, err := strconv.Atoi(v)
		if err != nil {
			return fallback
		}
		return i
	}
	return fallback
}
