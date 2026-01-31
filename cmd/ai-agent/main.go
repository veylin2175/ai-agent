package main

import (
	"ai-agent/internal/browser"
	"ai-agent/internal/config"
	"ai-agent/internal/interpreter"
	"log"
)

func main() {
	cfg, err := config.Load("config/local.yml")
	if err != nil {
		log.Fatal(err)
	}

	br, err := browser.Launch(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer br.Close()

	br.Page.SetDefaultTimeout(10000)

	_, err = br.Page.Goto("https://example.com")
	if err != nil {
		log.Fatal(err)
	}

	interp := interpreter.New(br.Page)

	_ = interp
}
