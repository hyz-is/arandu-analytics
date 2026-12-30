package unit_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hyz-is/arandu-analytics"
)

// platform stands in for every conversions API: it answers with the statuses it
// was given, the last one again and again, and keeps what it was sent.
type platform struct {
	mu       sync.Mutex
	answers  []int
	body     string
	requests []sentRequest
	arrived  chan struct{}
}

type sentRequest struct {
	method, url string
	header      http.Header
	body        map[string]any
	raw         string
}

func (p *platform) RoundTrip(r *http.Request) (*http.Response, error) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	sent := sentRequest{method: r.Method, url: r.URL.String(), header: r.Header.Clone(), raw: string(raw)}
	_ = json.Unmarshal(raw, &sent.body)
	p.requests = append(p.requests, sent)
	status := http.StatusOK
	if len(p.answers) > 0 {
		status = p.answers[0]
		if len(p.answers) > 1 {
			p.answers = p.answers[1:]
		}
	}
	if p.arrived != nil {
		p.arrived <- struct{}{}
	}
	if status == 0 {
		return nil, errors.New("connection refused with the key " + metaKey)
	}
	return &http.Response{StatusCode: status, Header: http.Header{"Location": {"https://elsewhere.example/"}},
		Body: io.NopCloser(strings.NewReader(p.body)), Request: r}, nil
}

func (p *platform) sent() []sentRequest {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]sentRequest(nil), p.requests...)
}

const metaKey = "EAAGm0PX4ZCpsBAKZCsecretsecretsecretsecretsecret"

// logs is a logger whose text is read while others write it.
type logs struct {
	mu   sync.Mutex
	text strings.Builder
}

func (l *logs) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.Write(p)
}

func (l *logs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.String()
}

func withMeta(t *testing.T, p *platform, log io.Writer) *analytics.Analytics {
	t.Helper()
	if log == nil {
		log = io.Discard
	}
	return build(t, analytics.Config{
		BaseURL: "https://site.example", MetaPixelID: "123456789012345", MetaConversionsToken: metaKey,
		Client: &http.Client{Transport: p}, Logger: slog.New(slog.NewTextHandler(log, nil)),
	})
}

// clicked is the request of a visitor who came from an advertisement of Meta.
func clicked(t *testing.T, a *analytics.Analytics, answer string) *http.Request {
	t.Helper()
	r := consent(t, a, http.MethodPost, "/checkout", answer)
	r.Header.Set("User-Agent", "Mozilla/5.0 (Test)")
	r.Header.Set("Referer", "https://site.example/planos?utm_source=facebook&email=maria@x.com")
	r.Header.Set("X-Forwarded-For", "203.0.113.7")
	r.AddCookie(&http.Cookie{Name: "_fbp", Value: "fb.1.1766000000000.1098115397"})
	r.AddCookie(&http.Cookie{Name: "_fbc", Value: "fb.1.1766000000000.IwAR0abc"})
	return r
}

func finish(t *testing.T, a *analytics.Analytics) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := a.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

var bought = analytics.Event{Name: analytics.Purchase, Order: "PED-1", Item: "Plano Destaque", Amount: 4990, Currency: "BRL"}

func TestMetaConversions(t *testing.T) {
	holdDestination(t, destinationCase{
		key: "meta_conversions", category: analytics.Advertising, field: "MetaConversionsToken", secret: metaKey, server: true,
		variables: map[string]string{"META_PIXEL_ID": "123456789012345", "META_CONVERSIONS_TOKEN": metaKey},
		malformed: map[string]string{"META_CONVERSIONS_TOKEN": metaKey},
		origins: map[string][]string{
			"script-src":  {"https://connect.facebook.net"},
			"img-src":     {"https://www.facebook.com"},
			"connect-src": {"https://www.facebook.com", "https://connect.facebook.net"},
		},
	})
	if _, err := analytics.New(analytics.Config{MetaPixelID: "123456789012345", MetaConversionsToken: metaKey}); err == nil || !strings.Contains(err.Error(), "BaseURL") {
		t.Errorf("without BaseURL: err = %v", err)
	}
}

func TestMetaIsToldTheLeastTheAPITakes(t *testing.T) {
	p := &platform{}
	a := withMeta(t, p, nil)
	before := time.Now().Unix()
	w := httptest.NewRecorder()
	if err := a.Track(w, clicked(t, a, "m0.a1"), bought); err != nil {
		t.Fatal(err)
	}
	finish(t, a)

	sent := p.sent()
	if len(sent) != 1 {
		t.Fatalf("requests = %d, want 1", len(sent))
	}
	r := sent[0]
	if r.method != http.MethodPost || r.url != "https://graph.facebook.com/v27.0/123456789012345/events" {
		t.Errorf("%s %s", r.method, r.url)
	}
	if r.body["access_token"] != metaKey {
		t.Error("the token is not in the body")
	}
	event := r.body["data"].([]any)[0].(map[string]any)
	if at := int64(event["event_time"].(float64)); at < before || at > time.Now().Unix() {
		t.Errorf("event_time = %d", at)
	}
	delete(event, "event_time")
	want := map[string]any{
		"event_name": "Purchase", "event_id": "PED-1", "action_source": "website",
		"event_source_url": "https://site.example/planos?utm_source=facebook",
		"user_data": map[string]any{
			"client_user_agent": "Mozilla/5.0 (Test)", "fbp": "fb.1.1766000000000.1098115397", "fbc": "fb.1.1766000000000.IwAR0abc",
		},
		"custom_data": map[string]any{"value": 49.9, "currency": "BRL"},
	}
	if !reflect.DeepEqual(event, want) {
		t.Errorf("event = %v\nwant    %v", event, want)
	}
	for _, private := range []string{"maria", "203.0.113.7", "client_ip_address", `"em"`, `"ph"`} {
		if strings.Contains(r.raw, private) {
			t.Errorf("the request carries %s: %s", private, r.raw)
		}
	}
	if len(w.Result().Cookies()) != 1 {
		t.Error("the pixel was not left the same event")
	}
}

func TestMetaIsToldNothingWithoutAYesOrWithoutTheClick(t *testing.T) {
	p := &platform{}
	a := withMeta(t, p, nil)
	for _, answer := range []string{"", "m0.a0", "m1.a0"} {
		if err := a.Track(httptest.NewRecorder(), clicked(t, a, answer), bought); err != nil {
			t.Fatal(err)
		}
		if _, ok := a.Visitor(clicked(t, a, answer)); ok {
			t.Errorf("%q: a visitor who did not accept was read", answer)
		}
	}
	stranger := consent(t, a, http.MethodPost, "/checkout", "m0.a1")
	stranger.Header.Set("User-Agent", "Mozilla/5.0")
	stranger.AddCookie(&http.Cookie{Name: "_fbp", Value: "maria@x.com"})
	if err := a.Track(httptest.NewRecorder(), stranger, bought); err != nil {
		t.Fatal(err)
	}
	finish(t, a)
	if sent := p.sent(); len(sent) != 0 {
		t.Errorf("Meta was told %v", sent)
	}
}

func TestThePageOfAnEventIsNeverPrivate(t *testing.T) {
	a := withMeta(t, &platform{}, nil)
	for referer, want := range map[string]string{
		"https://site.example/painel/pedidos/42": "https://site.example/",
		"https://elsewhere.example/planos":       "https://site.example/",
		"":                                       "https://site.example/",
		"https://site.example/convite/maria@x.com": "https://site.example/convite/-",
	} {
		r := clicked(t, a, "m0.a1")
		r.Header.Set("Referer", referer)
		if v, ok := a.Visitor(r); !ok || v.Page != want {
			t.Errorf("Referer %q: Page = %q, want %q", referer, v.Page, want)
		}
	}
}

// TestAStoredVisitorIsReportedLater is the payment confirmed by a webhook.
func TestAStoredVisitorIsReportedLater(t *testing.T) {
	p := &platform{}
	a := withMeta(t, p, nil)
	visitor, ok := a.Visitor(clicked(t, a, "m0.a1"))
	if !ok {
		t.Fatal("the visitor was not read")
	}
	stored, err := json.Marshal(visitor)
	if err != nil {
		t.Fatal(err)
	}
	var back analytics.Visitor
	if err := json.Unmarshal(stored, &back); err != nil {
		t.Fatal(err)
	}
	if err := a.Report(back, bought); err != nil {
		t.Fatal(err)
	}
	finish(t, a)
	if len(p.sent()) != 1 {
		t.Errorf("requests = %d", len(p.sent()))
	}
}

func TestADeliveryIsRetriedOnlyWhenItCouldWork(t *testing.T) {
	for name, c := range map[string]struct {
		status   int
		rejected bool
	}{
		"ok": {200, false}, "refused": {400, true}, "wrong key": {401, true}, "moved": {302, true},
		"timed out": {408, false}, "too many": {429, false}, "broken": {503, false}, "unreachable": {0, false},
	} {
		p := &platform{answers: []int{c.status}, body: `{"error":{"message":"Malformed access token ` + metaKey + `","code":190,"error_subcode":463}}`}
		a := withMeta(t, p, nil)
		deliveries, err := a.Deliveries(analytics.Visitor{UserAgent: "x", Page: "https://site.example/", MetaBrowser: "fb.1.1766000000000.1"}, bought, time.Now())
		if err != nil || len(deliveries) != 1 {
			t.Fatalf("deliveries = %v, %v", deliveries, err)
		}
		stored, _ := json.Marshal(deliveries[0])
		if strings.Contains(string(stored), metaKey) {
			t.Error("a delivery holds the key")
		}
		err = a.Deliver(t.Context(), deliveries[0])
		if (err == nil) != (c.status == 200) || errors.Is(err, analytics.ErrRejected) != c.rejected {
			t.Errorf("%s: err = %v", name, err)
		}
		if err != nil && strings.Contains(err.Error(), metaKey) {
			t.Errorf("%s: the error carries the key", name)
		}
		if c.status == 401 && !strings.Contains(err.Error(), "code=190 subcode=463") {
			t.Errorf("the error does not say Meta's codes: %v", err)
		}
		if len(p.sent()) != 1 {
			t.Errorf("%s: a redirect was followed", name)
		}
	}
	a := withMeta(t, &platform{}, nil)
	old := analytics.Delivery{Tool: "meta_conversions", At: time.Now().Add(-8 * 24 * time.Hour), Event: json.RawMessage(`{}`)}
	if err := a.Deliver(t.Context(), old); !errors.Is(err, analytics.ErrRejected) {
		t.Errorf("an event of last week: %v", err)
	}
	if err := a.Deliver(t.Context(), analytics.Delivery{Tool: "nobody", At: time.Now()}); !errors.Is(err, analytics.ErrRejected) {
		t.Errorf("a tool that is not on: %v", err)
	}
	if _, err := a.Deliveries(analytics.Visitor{}, analytics.Event{Name: analytics.Contact}, time.Now()); err == nil {
		t.Error("an event with no ID would be counted twice")
	}
}

// TestClosingGivesWhatIsWaitingOneLastAttempt also holds that nothing of the
// failure in the log is a key.
func TestClosingGivesWhatIsWaitingOneLastAttempt(t *testing.T) {
	log := &logs{}
	p := &platform{answers: []int{0, 503}, arrived: make(chan struct{}, 4), body: metaKey}
	a := withMeta(t, p, log)
	if err := a.Track(httptest.NewRecorder(), clicked(t, a, "m0.a1"), bought); err != nil {
		t.Fatal(err)
	}
	<-p.arrived // the first attempt failed, and the next is seconds away
	finish(t, a)
	if got := len(p.sent()); got != 2 {
		t.Errorf("attempts = %d, want the first and one last", got)
	}
	if text := log.String(); !strings.Contains(text, "event not delivered") || strings.Contains(text, metaKey) {
		t.Errorf("log = %s", text)
	}
	if err := a.Report(analytics.Visitor{UserAgent: "x", MetaBrowser: "fb.1.1766000000000.1"}, bought); err != nil {
		t.Fatal(err)
	}
	if len(p.sent()) != 2 || !strings.Contains(log.String(), "closing") {
		t.Error("an event after Close was sent, or went without a word")
	}
}
