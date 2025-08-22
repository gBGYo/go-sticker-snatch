package main

import (
	"github.com/gBGYo/go-sticker-snatch/internal/snatch"
	"log"
	"os"
	"strings"
)

func parseToken(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	_, token, found := strings.Cut(string(data), "=")
	if !found {
		log.Fatal("Could not parse token due to missing '=' in NAME=TOKEN pair")
	}
	return strings.TrimSpace(token)
}

func main() {
	token := parseToken(".env")
	snatch.Run(token)
}
