package main

import (
	"flag"
	"log"

	tgClient "example.com/project/clients/telegram"
	event_consumer "example.com/project/consumer/event-consumer"
	"example.com/project/events/telegram"
	"example.com/project/storage/files"
)

const (
	tgHost      = "api.telegram.org"
	storagePath = "events.db"
	batchSize   = 100
)

func main() {

	tg := tgClient.New(tgHost, musttoken())
	eventsProcessor := telegram.NewProcessor(
		tg,
		files.New(storagePath),
	)
	log.Print("Starting consumer...")
	consumer := event_consumer.New(
		eventsProcessor,
		eventsProcessor,
		batchSize,
	)
	if err := consumer.Start(); err != nil {
		log.Fatal("Consumer error: ", err)
	}
	// This is a sample Go program

}

func musttoken() string {
	token := flag.String("token-bot", "", "token for access")
	flag.Parse()
	if *token == "" {
		log.Fatal("Token is required %s", token)
	}
	return *token
}
