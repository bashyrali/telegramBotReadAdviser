package telegram

import "example.com/project/clients/telegram"

type Processor struct {
	tg     *telegram.TelegramClient
	offset int
	// storage storage.Storage
}
