package support

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/activity"
)

const openRouterURL = "https://openrouter.ai/api/v1/chat/completions"

type Settings struct {
	Provider   string
	Key        string
	Model      string
	LocalURL   string
	PrivacyURL string
}

func New(catalog activity.Catalog, demo bool, settings Settings) (*Service, error) {
	s := &Service{catalog: catalog, demo: demo}
	if settings.PrivacyURL != "" && !httpsURL(settings.PrivacyURL) {
		return nil, errors.New("SUPPORT_PRIVACY_URL must be an HTTPS URL")
	}
	var endpoint string
	switch settings.Provider {
	case "", "builtin":
		return s, nil
	case "openrouter-test":
		if strings.TrimSpace(settings.Key) == "" {
			return nil, errors.New("openrouter-test requires SUPPORT_AI_KEY")
		}
		endpoint = openRouterURL
	case "self-hosted":
		if !httpsURL(settings.LocalURL) || settings.PrivacyURL == "" {
			return nil, errors.New("self-hosted requires HTTPS SUPPORT_LOCAL_AI_URL and SUPPORT_PRIVACY_URL")
		}
		endpoint = settings.LocalURL
	default:
		return nil, errors.New("SUPPORT_AI_PROVIDER must be builtin, openrouter-test, or self-hosted")
	}
	if strings.TrimSpace(settings.Model) == "" {
		return nil, errors.New("configured support model requires SUPPORT_AI_MODEL")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	s.ai = &client{
		url: endpoint, key: settings.Key, model: settings.Model, openRouter: settings.Provider == "openrouter-test",
		http: &http.Client{Timeout: 6 * time.Second, Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		inFlight: make(chan struct{}, 2),
	}
	return s, nil
}

func httpsURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}

type client struct {
	url        string
	key        string
	model      string
	openRouter bool
	http       *http.Client
	inFlight   chan struct{}
	mu         sync.Mutex
	nextCall   time.Time
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (c *client) complete(ctx context.Context, facts, question string) string {
	select {
	case c.inFlight <- struct{}{}:
		defer func() { <-c.inFlight }()
	default:
		return ""
	}
	c.mu.Lock()
	now := time.Now()
	if now.Before(c.nextCall) {
		c.mu.Unlock()
		return ""
	}
	c.nextCall = now.Add(3 * time.Second)
	c.mu.Unlock()

	type routing struct {
		DataCollection string `json:"data_collection"`
		ZDR            bool   `json:"zdr"`
	}
	payload := struct {
		Model     string    `json:"model"`
		Messages  []message `json:"messages"`
		MaxTokens int       `json:"max_tokens"`
		Provider  *routing  `json:"provider,omitempty"`
	}{Model: c.model, Messages: []message{{"system", facts}, {"user", question}}, MaxTokens: 400}
	if c.openRouter {
		payload.Provider = &routing{DataCollection: "deny", ZDR: true}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(data))
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ""
	}
	var result struct {
		Choices []struct {
			Message      message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		} `json:"choices"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&result) != nil || len(result.Choices) == 0 {
		return ""
	}
	choice := result.Choices[0]
	text := strings.TrimSpace(choice.Message.Content)
	if choice.FinishReason == "length" || choice.FinishReason == "content_filter" || utf8.RuneCountInString(text) > 1600 {
		return ""
	}
	return text
}
