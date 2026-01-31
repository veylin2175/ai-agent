package main

import (
	"github.com/playwright-community/playwright-go"
	"log"
)

func main() {
	if err := playwright.Install(); err != nil {
		log.Fatal(err)
	}
}
