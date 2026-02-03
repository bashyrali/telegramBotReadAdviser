package telegram

import (
	"fmt"

	"example.com/project/clients/telegram"
	"example.com/project/events"
	"example.com/project/storage"
)

type Processor struct {
	tg      *telegram.TelegramClient
	offset  int
	storage storage.Storage
}

type Meta struct {
	ChatID   int
	Username string
}

func NewProcessor(tg *telegram.TelegramClient, storage storage.Storage) *Processor {
	return &Processor{
		tg:      tg,
		storage: storage,
	}
}

func (p *Processor) Fetch(limit int) ([]events.Event, error) {
	updates, err := p.tg.Updates(p.offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updates: %w", err)
	}

	if len(updates) == 0 {
		return nil, nil
	}

	result := make([]events.Event, 0, len(updates))

	for _, update := range updates {
		if update.Message == nil {
			continue
		}

		updType := fetchType(update)
		result = append(result, events.Event{
			Text: fetchText(update),
			Type: updType,
		})

		if updType == events.Message {
			result[len(result)-1].Meta = Meta{
				ChatID:   update.Message.Chat.ID,
				Username: update.Message.From.Username,
			}
		}
	}
	p.offset = updates[len(updates)-1].ID + 1
	return result, nil
}

func (p *Processor) Process(event events.Event) error {
	switch event.Type {
	case events.Message:
		return p.processMessage(event)
	default:
		return fmt.Errorf("unknown event type: %d", event.Type)
	}
}

func (p *Processor) processMessage(event events.Event) error {
	meta, err := meta(event)
	if err != nil {
		return fmt.Errorf("can't process message: %w", err)
	}

	if err := p.doCmd(event.Text, meta.ChatID, meta.Username); err != nil {
		return fmt.Errorf("can't process message: %w", err)
	}

	return nil
}

func meta(event events.Event) (Meta, error) {
	res, ok := event.Meta.(Meta)
	if !ok {
		return Meta{}, fmt.Errorf("unknown meta type")
	}

	return res, nil
}

func fetchText(upd telegram.Update) string {
	if upd.Message == nil {
		return ""
	}

	return upd.Message.Text
}

func fetchType(upd telegram.Update) events.Type {
	if upd.Message == nil {
		return events.Unknown
	}

	return events.Message
}
