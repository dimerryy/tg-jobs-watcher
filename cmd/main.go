package main

import (
	"log"
	"os"
)

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatal("missing env %s", key)
	}
	return v
}

func main() {
}
