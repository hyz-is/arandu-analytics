package analytics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// ErrRejected is an event a conversions API refused for what it says. Sending
// it again changes nothing.
var ErrRejected = errors.New("analytics: the conversions API refused the event")

const (
	// maxWaiting is how many deliveries may be pending in the background.
	maxWaiting = 512
	// maxInFlight is how many of them are talking to an API at one moment.
	maxInFlight = 4
	// maxEventAge is how old an event may be: both APIs refuse one of more
	// than seven days.
	maxEventAge = 7*24*time.Hour - time.Hour
)

// retryWaits is how long a delivery waits before each new attempt.
func retryWaits() []time.Duration {
	return []time.Duration{2 * time.Second, 10 * time.Second, time.Minute, 5 * time.Minute}
}

// serverSide is how a tool is told of an event from the application.
type serverSide struct {
	// event is the event as the API reads it, or nil when there is nothing to
	// send: the visitor did not come from the tool, or the tool has no such
	// event. It never holds a key.
	event func(c Config, v Visitor, e Event, at time.Time) (any, error)
	// request writes the call for one event.
	request func(ctx context.Context, c Config, event json.RawMessage) (*http.Request, error)
}

// Visitor is what the conversions APIs need to recognise their own click, read
// from the request of a visitor who accepted advertising. It names nobody: no
// e-mail, telephone, name or IP address is in it.
//
// It is plain data, so an application whose event happens later, and not in a
// request of the visitor -- a payment confirmed by a webhook -- keeps it with
// the order and hands it to Report when the payment arrives.
type Visitor struct {
	// UserAgent is the browser's name for itself.
	UserAgent string `json:"user_agent,omitempty"`
	// Page is the public address the visitor was on, cleaned.
	Page string `json:"page"`
	// Click identifiers, as each tool's own cookie holds them.
	MetaBrowser     string `json:"meta_browser,omitempty"`
	MetaClick       string `json:"meta_click,omitempty"`
	OpenAIReference string `json:"openai_reference,omitempty"`
}

// Visitor reads the request. It reports false for a visitor who did not accept
// advertising, and when no conversions API is on.
func (a *Analytics) Visitor(r *http.Request) (Visitor, bool) {
	if !a.On() || !a.Choice(r).Accepts(Advertising) || !a.hasServer() {
		return Visitor{}, false
	}
	return Visitor{
		UserAgent:       printable(r.UserAgent(), 512),
		Page:            a.pageOf(r),
		MetaBrowser:     cookieValue(r, "_fbp"),
		MetaClick:       cookieValue(r, "_fbc"),
		OpenAIReference: cookieValue(r, "__oppref"),
	}, true
}

func (a *Analytics) hasServer() bool {
	for _, d := range a.active {
		if d.server != nil {
			return true
		}
	}
	return false
}

// pageOf is the page the request was made from. A form is sent from the page
// the Referer names; the private area is named by the site's first page alone.
func (a *Analytics) pageOf(r *http.Request) string {
	path := r.URL.RequestURI()
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		path = "/"
		if rest, ours := strings.CutPrefix(r.Referer(), a.origin+"/"); ours {
			path = "/" + rest
		}
	}
	address, _ := a.CleanAddress(path)
	bare, _, _ := strings.Cut(address, "?")
	if !strings.HasPrefix(address, "/") || a.Private(bare) {
		address = "/"
	}
	return a.origin + address
}

// cookieValue is a cookie's value when it is short printable text with none of
// the characters that mean something in a page or in JSON.
func cookieValue(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err != nil || strings.ContainsAny(cookie.Value, "{}<>\"'\\ ") {
		return ""
	}
	if value := printable(cookie.Value, 512); value == cookie.Value {
		return value
	}
	return ""
}

// printable is text with everything outside printable ASCII removed, cut at
// limit.
func printable(text string, limit int) string {
	text = strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e {
			return -1
		}
		return r
	}, text)
	if len(text) > limit {
		return text[:limit]
	}
	return text
}

// Delivery is one event addressed to one conversions API. It holds no key, so
// an application with a durable queue stores it as it is and calls Deliver from
// its job.
type Delivery struct {
	// Tool is the key of the tool it is for, and Name the event's.
	Tool string `json:"tool"`
	Name string `json:"name"`
	// At is when the event happened.
	At time.Time `json:"at"`
	// Event is the event as the API reads it.
	Event json.RawMessage `json:"event"`
}

// Deliveries is the event addressed to every conversions API that has something
// to be told about this visitor. It needs the ID the browser was given, so the
// two are counted once.
func (a *Analytics) Deliveries(v Visitor, e Event, at time.Time) ([]Delivery, error) {
	if e.ID == "" && e.Order == "" {
		return nil, errors.New("analytics: event: an ID is required to send it from the server")
	}
	e = e.identified()
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if !a.On() {
		return nil, nil
	}
	out := []Delivery{}
	for _, d := range a.active {
		if d.server == nil {
			continue
		}
		event, err := d.server.event(a.config, v, e, at)
		if err != nil {
			return nil, err
		}
		if event == nil {
			continue
		}
		body, err := json.Marshal(event)
		if err != nil {
			return nil, err
		}
		out = append(out, Delivery{Tool: d.tool.Key, Name: e.Name, At: at, Event: body})
	}
	return out, nil
}

// Report sends the event to the conversions APIs in the background, now, with
// new attempts when an API is unreachable. It is what Track does with the
// request's own visitor.
//
// The attempts live in this process: one that restarts loses what it had not
// sent, unless Close was given time. An application that cannot lose one calls
// Deliveries and Deliver from its own queue instead.
func (a *Analytics) Report(v Visitor, e Event) error {
	deliveries, err := a.Deliveries(v, e, time.Now())
	if err != nil {
		return err
	}
	for _, d := range deliveries {
		a.send(d)
	}
	return nil
}

// send runs one delivery in the background, or logs that there is no room.
func (a *Analytics) send(d Delivery) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.closed {
		a.log.Warn("analytics: event not sent, the application is closing", "tool", d.Tool, "event", d.Name)
		return
	}
	select {
	case a.slots <- struct{}{}:
	default:
		a.log.Warn("analytics: event not sent, too many are waiting", "tool", d.Tool, "event", d.Name)
		return
	}
	a.sending.Add(1)
	go func() {
		defer a.sending.Done()
		defer func() { <-a.slots }()
		a.attempt(d)
	}()
}

// attempt delivers, waiting between attempts. Closing cuts a wait short, and
// what it was waiting for gets one last attempt.
func (a *Analytics) attempt(d Delivery) {
	for try := 0; ; try++ {
		a.inFlight <- struct{}{}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		err := a.Deliver(ctx, d)
		cancel()
		<-a.inFlight
		if err == nil {
			return
		}
		if errors.Is(err, ErrRejected) || try >= len(a.waits) {
			a.log.Warn("analytics: event not delivered", "tool", d.Tool, "event", d.Name, "attempts", try+1, "error", err)
			return
		}
		timer := time.NewTimer(a.waits[try])
		select {
		case <-timer.C:
		case <-a.closing:
			timer.Stop()
			try = len(a.waits) - 1
		}
	}
}

// Deliver sends one delivery and waits for the answer. An error that wraps
// ErrRejected is final; any other is worth another attempt. No error holds a
// key or what the API answered beyond its codes.
func (a *Analytics) Deliver(ctx context.Context, d Delivery) error {
	if time.Since(d.At) > maxEventAge {
		return fmt.Errorf("%w: it happened more than seven days ago", ErrRejected)
	}
	var server *serverSide
	for _, active := range a.active {
		if active.tool.Key == d.Tool {
			server = active.server
		}
	}
	if server == nil {
		return fmt.Errorf("%w: %s is not on", ErrRejected, d.Tool)
	}
	request, err := server.request(ctx, a.config, d.Event)
	if err != nil {
		return fmt.Errorf("%w: the request could not be written", ErrRejected)
	}
	answer, err := a.client.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("analytics: %s: %w", d.Tool, ctx.Err())
		}
		// The client's own error names the address and nothing else, and it is
		// left out all the same: one line is not worth a rule with exceptions.
		return fmt.Errorf("analytics: %s could not be reached", d.Tool)
	}
	defer func() { _ = answer.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(answer.Body, 8<<10))
	switch status := answer.StatusCode; {
	case status >= 200 && status < 300:
		return nil
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
		return fmt.Errorf("analytics: %s answered %d%s", d.Tool, status, errorCodes(body))
	default:
		return fmt.Errorf("%w: %s answered %d%s", ErrRejected, d.Tool, status, errorCodes(body))
	}
}

// errorCode is a code written as a word: "invalid_api_key".
var errorCode = regexp.MustCompile(`^[a-z][a-z_]{0,39}$`)

// errorCodes is the codes of an API's error and never its message: Meta's
// message for a wrong token repeats the token.
func errorCodes(body []byte) string {
	var answer struct {
		Error struct {
			Code    any `json:"code"`
			Subcode any `json:"error_subcode"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &answer) != nil {
		return ""
	}
	out := ""
	for i, code := range []any{answer.Error.Code, answer.Error.Subcode} {
		name := []string{"code", "subcode"}[i]
		switch code := code.(type) {
		case float64:
			out += fmt.Sprintf(" %s=%.0f", name, code)
		case string:
			if errorCode.MatchString(code) {
				out += " " + name + "=" + code
			}
		}
	}
	return out
}

// apiClient is the client the conversions APIs are called with. A redirect is
// an answer and not an instruction: following one would hand the key and the
// event to wherever it points.
func apiClient(given *http.Client) *http.Client {
	client := &http.Client{Timeout: 15 * time.Second}
	if given != nil {
		copied := *given
		client = &copied
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client
}
