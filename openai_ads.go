package analytics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

const openAIConversionsURL = "https://bzr.openai.com/v1/events"

var (
	// openAIPixel is loose on purpose: OpenAI publishes no format.
	openAIPixel = regexp.MustCompile(`^[A-Za-z0-9_-]{6,128}$`)
	openAIKey   = regexp.MustCompile(`^[A-Za-z0-9_.-]{20,512}$`)
)

func checkOpenAIPixel(c Config) []error {
	if openAIPixel.MatchString(c.OpenAIPixelID) {
		return nil
	}
	return []error{malformed("OpenAIPixelID", c.OpenAIPixelID, "a pixel ID of OpenAI")}
}

// openAIAds is the measurement pixel of the advertisements in ChatGPT.
var openAIAds = destination{
	tool: Tool{
		Key: "openai_ads", Name: "ChatGPT Ads", Category: Advertising,
		Company: "OpenAI", Country: "Estados Unidos",
		Purpose: "Saber se um anúncio no ChatGPT trouxe um cadastro, um contato ou uma compra.",
		Data:    "O endereço do site sem a página, o navegador, o endereço IP da conexão, o identificador do clique no anúncio, o evento e o valor quando é uma compra.",
		Cookies: []Cookie{
			{Name: "__oppref", Duration: "30 dias"},
			{Name: "__obref", Duration: "365 dias"},
			{Name: "__oaiq_consent", Duration: "30 dias"},
			{Name: "oaiq_consent", Duration: NotPublished},
			{Name: "oaiq_cs:*", Duration: "a visita"},
		},
		PrivacyURL: "https://openai.com/policies/row-privacy-policy/",
	},
	on:      func(c Config) bool { return c.OpenAIPixelID != "" },
	check:   checkOpenAIPixel,
	options: func(c Config) map[string]any { return map[string]any{"id": c.OpenAIPixelID} },
	policy: map[string][]string{
		"script-src":  {"https://bzrcdn.openai.com"},
		"img-src":     {"https://bzr.openai.com"},
		"connect-src": {"https://bzr.openai.com", "https://bzrcdn.openai.com"},
	},
}

// openAIConversions is the same told from the server.
var openAIConversions = destination{
	tool: Tool{
		Key: "openai_conversions", Name: "API de Conversões do ChatGPT Ads", Category: Advertising,
		Company: "OpenAI", Country: "Estados Unidos",
		Purpose:    "Confirmar à OpenAI, pelo nosso servidor, o cadastro, o contato ou a compra que um anúncio no ChatGPT trouxe, mesmo quando o navegador não consegue.",
		Data:       "O evento, a página, o identificador do clique no anúncio (__oppref) e o valor quando é uma compra. Não enviamos nome, e-mail, telefone, CPF, endereço IP nem o nome do navegador.",
		PrivacyURL: "https://openai.com/policies/row-privacy-policy/", Server: true,
	},
	on: func(c Config) bool { return c.OpenAIConversionsKey != "" },
	check: func(c Config) []error {
		var errs []error
		if c.OpenAIPixelID == "" {
			errs = append(errs, errors.New("OpenAIConversionsKey needs OpenAIPixelID: the pixel is what keeps the click"))
		}
		if !openAIKey.MatchString(string(c.OpenAIConversionsKey)) {
			errs = append(errs, errors.New("OpenAIConversionsKey is not an API key"))
		}
		return errs
	},
	server: &serverSide{event: openAIEvent, request: openAIRequest},
}

type openAIServerEvent struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Custom    string         `json:"custom_event_name,omitempty"`
	At        int64          `json:"timestamp_ms"`
	Action    string         `json:"action_source"`
	Source    string         `json:"source_url"`
	Reference string         `json:"oppref"`
	Data      map[string]any `json:"data"`
}

// openAIEvent answers nothing for a visitor no advertisement brought: without
// the click there is only the person to match by, and that is never sent.
func openAIEvent(_ Config, v Visitor, e Event, at time.Time) (any, error) {
	if v.OpenAIReference == "" {
		return nil, nil
	}
	event := openAIServerEvent{ID: e.ID, At: at.UnixMilli(), Action: "web", Source: v.Page, Reference: v.OpenAIReference}
	kind := "customer_action"
	switch e.Name {
	case SignUp:
		event.Type = "registration_completed"
	case Contact:
		event.Type = "lead_created"
	case Purchase:
		event.Type, kind = "order_created", "contents"
	default:
		event.Type, event.Custom, kind = "custom", e.Name, "custom"
	}
	event.Data = map[string]any{"type": kind}
	if e.Currency != "" {
		event.Data["amount"], event.Data["currency"] = e.Amount, e.Currency
	}
	return event, nil
}

func openAIRequest(ctx context.Context, c Config, event json.RawMessage) (*http.Request, error) {
	body, err := json.Marshal(map[string]any{"events": []json.RawMessage{event}})
	if err != nil {
		return nil, err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, openAIConversionsURL+"?pid="+url.QueryEscape(c.OpenAIPixelID), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+string(c.OpenAIConversionsKey))
	r.Header.Set("Content-Type", "application/json")
	return r, nil
}
