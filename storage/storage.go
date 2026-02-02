package storage

import (
	"crypto/sha1"
	"fmt"
	"io"
)

type Storage interface {
	Save(p *Page) error
	PickRandom(userName string) (*Page, error)
	Remove(p *Page) error
	IsExists(p *Page) (bool, error)
}

type Page struct {
	URL      string
	Username string
	// CreatedAt time.Time
}

func (p Page) Hash() (string, error) {
	// Implement a hashing function for the Page struct
	h := sha1.New()
	if _, err := io.WriteString(h, p.URL); err != nil {
		return "", fmt.Errorf("Can t calculate hash %w", err)
	}
	if _, err := io.WriteString(h, p.Username); err != nil {
		return "", fmt.Errorf("Can t calculate hash %w", err)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
