package telegram

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
)

const (
	getUpdatesMethod  = "getUpdates"
	sendMessageMethod = "sendMessage"
)

type TelegramClient struct {
	host     string
	basePath string
	client   http.Client
}

func New(host, token string) *TelegramClient {
	return &TelegramClient{
		host:     host,
		basePath: "/bot" + token,
		client:   http.Client{},
	}
}

func newBaseURL(token string) string {
	return "bot" + token
}

func (c *TelegramClient) Updates(offset int, limit int) (updates []Update, err error) {

	// defer func() { err = fmt.Errorf("updates doRequest fail: %w", err) }()

	q := url.Values{}
	q.Add("offset", strconv.Itoa(offset))
	q.Add("limit", strconv.Itoa(limit))

	data, err := c.doRequest(getUpdatesMethod, q)
	if err != nil {
		return nil, err
	}

	var res UpdateResponse

	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}

	return res.Result, nil
}

func (c *TelegramClient) SendMessage(chatID int, text string) error {
	q := url.Values{}
	q.Add("chat_id", strconv.Itoa(chatID))
	q.Add("text", text)

	_, err := c.doRequest(sendMessageMethod, q)
	if err != nil {
		return fmt.Errorf("can't send message: %w", err)
	}

	return nil
}

func (c *TelegramClient) doRequest(method string, query url.Values) (data []byte, err error) {
	// defer func() { err = fmt.Errorf("doRequest fail: %w", err) }()

	u := url.URL{
		Scheme: "https",
		Host:   c.host,
		Path:   path.Join(c.basePath, method),
	}

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	req.URL.RawQuery = query.Encode()

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Cant do requset : %w", err)
	}
	// defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Cant do requset : %w", err)
	}

	return body, nil
}
