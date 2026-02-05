package event_consumer

import (
	"log"
	"time"

	"example.com/project/events"
)

type Consumer struct {
	// Add fields as necessary
	fetcher   events.Fetcher
	processor events.Processor
	batchSize int
}

func New(fetcher events.Fetcher, processor events.Processor, batchSize int) *Consumer {
	return &Consumer{
		fetcher:   fetcher,
		processor: processor,
		batchSize: batchSize,
	}
}

func (c *Consumer) Start() error {
	// Implementation for starting the consumer
	for {
		gotEvents, err := c.fetcher.Fetch(c.batchSize)
		if err != nil {
			log.Printf("[ERR] consumer: %s", err.Error())
			continue
		}
		if len(gotEvents) == 0 {
			time.Sleep(1 * time.Second)
		}
		if err := c.handleEvents(gotEvents); err != nil {
			log.Printf("[ERR] consumer: %s", err.Error())
			continue
		}
	}

}
func (c *Consumer) handleEvents(events []events.Event) error {
	for _, ev := range events {
		log.Printf("Event received: %v", ev.Text)
		if err := c.processor.Process(ev); err != nil {
			log.Print("[ERR] can't handle event: %s", err.Error())
			continue
		}
	}
	return nil

}
