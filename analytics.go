package analytics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Analytics is the tools of one application, built once at boot. It is safe
// for concurrent use.
type Analytics struct {
	config  Config
	origin  string
	private []string
	active  []destination
	version string
	policy  map[string][]string
	client  *http.Client
	log     *slog.Logger

	// The deliveries in the background: see delivery.go.
	sending  sync.WaitGroup
	slots    chan struct{}
	inFlight chan struct{}
	closing  chan struct{}
	once     sync.Once
	mu       sync.RWMutex
	closed   bool
	waits    []time.Duration
}

// New checks the configuration and returns the tools that are on. A code in
// the wrong format is an error that names the field, so a typing mistake stops
// the application at boot instead of losing the visits of a week.
func New(c Config) (*Analytics, error) {
	if c.CookieName == "" {
		c.CookieName = DefaultCookieName
	}
	if c.ConsentDays == 0 {
		c.ConsentDays = DefaultConsentDays
	}
	errs := c.check()

	a := &Analytics{
		config: c, private: append(DefaultPrivatePaths(), c.PrivatePaths...),
		policy: map[string][]string{}, client: apiClient(c.Client), log: c.Logger,
		slots: make(chan struct{}, maxWaiting), inFlight: make(chan struct{}, maxInFlight),
		closing: make(chan struct{}), waits: retryWaits(),
	}
	if a.log == nil {
		a.log = slog.Default()
	}
	if c.BaseURL != "" {
		a.origin, _ = origin(c.BaseURL) // checked above
	}

	keys := []string{}
	for _, d := range destinations {
		if !d.on(c) {
			continue
		}
		errs = append(errs, d.check(c)...)
		if d.server != nil && c.BaseURL == "" {
			errs = append(errs, fmt.Errorf("BaseURL is required by %s", d.tool.Name))
		}
		a.active = append(a.active, d)
		keys = append(keys, d.tool.Key)
		for directive, sources := range d.policy {
			for _, source := range sources {
				if !contains(a.policy[directive], source) {
					a.policy[directive] = append(a.policy[directive], source)
				}
			}
		}
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("analytics: %w", errors.Join(errs...))
	}

	// The choice was made about a list of tools. Another list is another
	// question, so the version of the choice is the list itself.
	sum := sha256.Sum256([]byte(strings.Join(keys, ",")))
	a.version = hex.EncodeToString(sum[:])[:8]
	return a, nil
}

// On reports whether any tool is configured. While it is false there is
// nothing to ask, and components.Consent draws nothing.
func (a *Analytics) On() bool { return a != nil && len(a.active) > 0 }

// Uses reports whether a tool of the category is on.
func (a *Analytics) Uses(c Category) bool {
	if a == nil {
		return false
	}
	for _, d := range a.active {
		if d.tool.Category == c {
			return true
		}
	}
	return false
}

// Tools is every tool that is on, for the privacy policy: a policy drawn from
// it never names a tool that does not run, and never leaves out one that does.
func (a *Analytics) Tools() []Tool {
	if a == nil {
		return nil
	}
	out := make([]Tool, 0, len(a.active))
	for _, d := range a.active {
		tool := d.tool
		tool.Cookies = append([]Cookie(nil), tool.Cookies...)
		out = append(out, tool)
	}
	return out
}

// ConsentCookie is the cookie the choice itself is kept in. It is necessary:
// without it the question would be asked on every page.
func (a *Analytics) ConsentCookie() Cookie {
	return Cookie{Name: a.config.CookieName, Duration: fmt.Sprintf("%d dias", a.config.ConsentDays)}
}

// ClientProps is what the page's script is given: the public codes of the
// tools, the cookies to delete when one is refused, and the rules for
// addresses. No key of a conversions API is in it.
func (a *Analytics) ClientProps() map[string]any {
	tools := []map[string]any{}
	for _, d := range a.active {
		if d.options == nil {
			continue
		}
		cookies := []string{}
		for _, cookie := range d.tool.Cookies {
			if !cookie.ThirdParty {
				cookies = append(cookies, cookie.Name)
			}
		}
		tools = append(tools, map[string]any{
			"key": d.tool.Key, "category": string(d.tool.Category),
			"options": d.options(a.config), "cookies": cookies,
		})
	}
	return map[string]any{
		"cookie": a.config.CookieName, "version": a.version, "days": a.config.ConsentDays,
		"tools": tools, "private": a.private, "public": a.config.PublicPaths,
		"parameters": a.config.AllowedParameters,
	}
}

// Close waits for the events still being sent to the conversions APIs, or for
// ctx. The application calls it while shutting down.
func (a *Analytics) Close(ctx context.Context) error {
	if a == nil {
		return nil
	}
	a.once.Do(func() {
		a.mu.Lock()
		a.closed = true
		a.mu.Unlock()
		close(a.closing)
	})
	done := make(chan struct{})
	go func() { a.sending.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
