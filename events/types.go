package events

type Event struct {
	Type    Type
	Text    string
	ID      int
	Payload string
}
type Fetcher interface {
	Fetch(limit int, offset int) (events []Event, err error)
}

type Processor interface {
	Process(event Event) error
}

type Type int

const (
	Unknown Type = iota
	Message
)
