package main

import (
	"flag"
	"log"

	"example.com/project/clients/telegram"
	"example.com/project/events"
)

const (
	tgHost = "https://api.telegram.org"
)

func main() {

	tg := telegram.New(tgHost, musttoken())
	fetcher := events.Fetcher()

	//processor := processor.New()

	//consumer.Start(fetcher, processor)
	// This is a sample Go program

}
func musttoken() string {
	token := flag.String("token-bot", "default_token", "token for access")
	flag.Parse()
	if *token != "default_token" {
		log.Fatal("Token is required")
	}
	return *token
}
