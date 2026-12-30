package unit_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hyz-is/arandu-analytics"
)

const openAIKey = "conv_secretsecretsecretsecretsecret"

func TestOpenAIAds(t *testing.T) {
	holdDestination(t, destinationCase{
		key: "openai_ads", category: analytics.Advertising, field: "OpenAIPixelID",
		variables: map[string]string{"OPENAI_ADS_PIXEL_ID": "pixel_123456"},
		malformed: map[string]string{"OPENAI_ADS_PIXEL_ID": "pixel 123456"},
		origins: map[string][]string{
			"script-src":  {"https://bzrcdn.openai.com"},
			"img-src":     {"https://bzr.openai.com"},
			"connect-src": {"https://bzr.openai.com", "https://bzrcdn.openai.com"},
		},
	})
}

func TestOpenAIConversions(t *testing.T) {
	c := destinationCase{
		key: "openai_conversions", category: analytics.Advertising, field: "OpenAIConversionsKey", secret: openAIKey, server: true,
		variables: map[string]string{"OPENAI_ADS_PIXEL_ID": "pixel_123456", "OPENAI_ADS_CONVERSIONS_KEY": openAIKey},
		malformed: map[string]string{"OPENAI_ADS_CONVERSIONS_KEY": openAIKey},
		origins: map[string][]string{
			"script-src":  {"https://bzrcdn.openai.com"},
			"img-src":     {"https://bzr.openai.com"},
			"connect-src": {"https://bzr.openai.com", "https://bzrcdn.openai.com"},
		},
	}
	holdDestination(t, c)
	c.malformed = map[string]string{"OPENAI_ADS_PIXEL_ID": "pixel_123456", "OPENAI_ADS_CONVERSIONS_KEY": openAIKey + " and more"}
	holdDestination(t, c)
}

func withOpenAI(t *testing.T, p *platform, log io.Writer) *analytics.Analytics {
	t.Helper()
	return build(t, analytics.Config{
		BaseURL: "https://site.example", OpenAIPixelID: "pixel_123456", OpenAIConversionsKey: openAIKey,
		Client: &http.Client{Transport: p}, Logger: slog.New(slog.NewTextHandler(log, nil)),
	})
}

func TestOpenAIIsToldTheClickAndTheSaleAlone(t *testing.T) {
	p, log := &platform{}, &logs{}
	a := withOpenAI(t, p, log)
	r := clicked(t, a, "m0.a1")
	r.AddCookie(&http.Cookie{Name: "__oppref", Value: "oppref_abc"})
	if err := a.Track(httptest.NewRecorder(), r, bought); err != nil {
		t.Fatal(err)
	}
	finish(t, a)
	sent := p.sent()
	if len(sent) != 1 {
		t.Fatalf("OpenAI was told %d times", len(sent))
	}
	if got := sent[0].method + " " + sent[0].url; got != "POST https://bzr.openai.com/v1/events?pid=pixel_123456" {
		t.Errorf("request = %s", got)
	}
	if sent[0].header.Get("Authorization") != "Bearer "+openAIKey {
		t.Error("the request does not carry the key")
	}
	events, _ := sent[0].body["events"].([]any)
	if len(events) != 1 {
		t.Fatalf("body = %s", sent[0].raw)
	}
	event, _ := events[0].(map[string]any)
	at, _ := event["timestamp_ms"].(float64)
	if age := time.Since(time.UnixMilli(int64(at))); age < -time.Second || age > time.Minute {
		t.Errorf("timestamp_ms = %v", event["timestamp_ms"])
	}
	if id, _ := event["id"].(string); id == "" {
		t.Error("the event has no ID, and the pixel's would count twice")
	}
	delete(event, "timestamp_ms")
	delete(event, "id")
	want := map[string]any{
		"type": "order_created", "action_source": "web", "source_url": "https://site.example/planos?utm_source=facebook", "oppref": "oppref_abc",
		"data": map[string]any{"type": "contents", "amount": 4990.0, "currency": "BRL"},
	}
	if !reflect.DeepEqual(event, want) {
		t.Errorf("event = %v, want %v", event, want)
	}
	for _, never := range []string{"maria", "203.0.113.7", "Mozilla", "fb.1."} {
		if strings.Contains(sent[0].raw, never) {
			t.Errorf("the body carries %q: %s", never, sent[0].raw)
		}
	}
	if strings.Contains(log.String(), openAIKey) || strings.Contains(sent[0].raw, openAIKey) {
		t.Error("the key left its header")
	}
}

func TestOpenAINamesEachEvent(t *testing.T) {
	p := &platform{}
	a := withOpenAI(t, p, io.Discard)
	r := clicked(t, a, "m0.a1")
	r.AddCookie(&http.Cookie{Name: "__oppref", Value: "oppref_abc"})
	for _, name := range []string{analytics.SignUp, analytics.Contact, "quote_requested"} {
		if err := a.Track(httptest.NewRecorder(), r, analytics.Event{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	finish(t, a)
	got := map[string]string{}
	for _, request := range p.sent() {
		event, _ := request.body["events"].([]any)[0].(map[string]any)
		custom, _ := event["custom_event_name"].(string)
		kind, _ := event["data"].(map[string]any)["type"].(string)
		got[event["type"].(string)+"/"+custom] = kind
	}
	want := map[string]string{"registration_completed/": "customer_action", "lead_created/": "customer_action", "custom/quote_requested": "custom"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("told %v, want %v", got, want)
	}
}

func TestOpenAIIsToldNothingWithoutTheClickOrAYes(t *testing.T) {
	p := &platform{}
	a := withOpenAI(t, p, io.Discard)
	refused := clicked(t, a, "m1.a0")
	refused.AddCookie(&http.Cookie{Name: "__oppref", Value: "oppref_abc"})
	for _, r := range []*http.Request{refused, clicked(t, a, "m0.a1")} {
		if err := a.Track(httptest.NewRecorder(), r, bought); err != nil {
			t.Fatal(err)
		}
	}
	finish(t, a)
	if sent := p.sent(); len(sent) != 0 {
		t.Errorf("OpenAI was told %v", sent)
	}
}
