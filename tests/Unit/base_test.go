package unit_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hyz-is/arandu-analytics"
	"github.com/hyz-is/arandu-analytics/components"
)

const sitePolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; frame-ancestors 'none'"

// build is New for a configuration that has to be valid.
func build(t *testing.T, c analytics.Config) *analytics.Analytics {
	t.Helper()
	a, err := analytics.New(c)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

// environment is FromEnv's reader over a map.
func environment(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

// TestWithNoCodeThePackageDoesNothing is the state of an application that
// installed it and configured nothing: no question, no origin, no list.
func TestWithNoCodeThePackageDoesNothing(t *testing.T) {
	a := build(t, analytics.FromEnv(environment(nil)))
	if a.On() || len(a.Tools()) != 0 || a.Uses(analytics.Advertising) {
		t.Fatal("something is on with no code configured")
	}
	if got := string(components.Consent(components.ConsentProps{Analytics: a})); strings.TrimSpace(got) != "" {
		t.Errorf("the question is drawn with nothing to ask: %s", got)
	}
	if got := string(components.Tools(components.ToolsProps{Analytics: a})); !strings.Contains(got, "não usa nenhuma ferramenta") {
		t.Errorf("the list does not say it is empty: %s", got)
	}

	handler := a.Headers()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Security-Policy", sitePolicy)
		_, _ = w.Write([]byte("ok"))
	}))
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := answer.Header().Get("Content-Security-Policy"); got != sitePolicy {
		t.Errorf("the policy changed to %q", got)
	}
	if err := a.Track(answer, httptest.NewRequest(http.MethodGet, "/", nil), analytics.Event{Name: analytics.Contact}); err != nil {
		t.Errorf("Track with nothing on: %v", err)
	}
	var none *analytics.Analytics
	if none.On() || none.Tools() != nil || none.Close(t.Context()) != nil {
		t.Error("a nil Analytics is not off")
	}
}

func TestSettingsThatAreWrongStopTheBoot(t *testing.T) {
	for name, c := range map[string]analytics.Config{
		"CookieName":        {CookieName: "a b"},
		"ConsentDays":       {ConsentDays: 400},
		"path":              {PrivatePaths: []string{"painel"}},
		"AllowedParameters": {AllowedParameters: []string{"a b"}},
		"BaseURL":           {BaseURL: "example.com"},
	} {
		if _, err := analytics.New(c); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// TestBothSidesCleanTheSameAddresses reads the file the page's script is also
// run against.
func TestBothSidesCleanTheSameAddresses(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(packageRoot(t), "tests", "Unit", "testdata", "addresses.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Raw, Address string
		Clean        bool
	}
	if err := json.Unmarshal(body, &cases); err != nil {
		t.Fatal(err)
	}
	a := build(t, analytics.Config{AllowedParameters: []string{"categoria"}})
	for _, c := range cases {
		if address, clean := a.CleanAddress(c.Raw); address != c.Address || clean != c.Clean {
			t.Errorf("CleanAddress(%q) = %q, %v; want %q, %v", c.Raw, address, clean, c.Address, c.Clean)
		}
	}
	if address, _ := a.CleanAddress("https://site.example/planos?q=1#a"); address != "https://site.example/planos" {
		t.Errorf("an absolute address became %q", address)
	}
}

func TestThePrivateAreaIsWholeSegments(t *testing.T) {
	a := build(t, analytics.Config{PrivatePaths: []string{"/anunciante/"}, PublicPaths: []string{"/criar-conta/pronto"}})
	for path, want := range map[string]bool{
		"/": false, "/contato": false, "/painel": true, "/painel/": true, "/painel/planos": true, "/paineis": false,
		"/conta": true, "/criar-conta": true, "/criar-conta/pronto": false, "/anunciante": true, "/anunciante/1": true,
	} {
		if got := a.Private(path); got != want {
			t.Errorf("Private(%q) = %v", path, got)
		}
	}
}

func TestAnEventIsValidatedAndSaysNothingAboutAPerson(t *testing.T) {
	purchase := analytics.Event{Name: analytics.Purchase, Order: "PED-1", Item: "Plano Destaque", Amount: 4990, Currency: "BRL"}
	for _, e := range []analytics.Event{
		{Name: analytics.SignUp}, {Name: "open_map", ID: "x-1"}, purchase,
		{Name: analytics.Purchase, Order: "2026123000012", Item: "Plano", Currency: "BRL"},
	} {
		if err := e.Validate(); err != nil {
			t.Errorf("%+v: %v", e, err)
		}
	}
	with := func(change func(*analytics.Event)) analytics.Event { e := purchase; change(&e); return e }
	for name, e := range map[string]analytics.Event{
		"no name":            {},
		"upper case":         {Name: "SignUp"},
		"the page view":      {Name: analytics.PageView},
		"a reserved prefix":  {Name: "google_x"},
		"an e-mail as ID":    {Name: analytics.Contact, ID: "maria@x.com"},
		"a CPF as ID":        {Name: analytics.Contact, ID: "123.456.789-09"},
		"no currency":        with(func(e *analytics.Event) { e.Currency = "" }),
		"no order":           with(func(e *analytics.Event) { e.Order = "" }),
		"no item":            with(func(e *analytics.Event) { e.Item = "" }),
		"a telephone":        with(func(e *analytics.Event) { e.Item = "11 98888-7777" }),
		"a negative amount":  with(func(e *analytics.Event) { e.Amount = -1 }),
		"a lower-case money": with(func(e *analytics.Event) { e.Currency = "brl" }),
	} {
		if e.Validate() == nil {
			t.Errorf("%s was accepted: %+v", name, e)
		}
	}
	for range 200 {
		if err := (analytics.Event{Name: analytics.Contact, ID: analytics.NewEventID()}).Validate(); err != nil {
			t.Fatalf("a random ID was refused: %v", err)
		}
	}
}

// TestAKeyIsNeverPrinted holds every way Go has of writing a value.
func TestAKeyIsNeverPrinted(t *testing.T) {
	key := analytics.Secret("sk-very-secret")
	holder := struct{ Key analytics.Secret }{key}
	encoded, err := json.Marshal(holder)
	if err != nil {
		t.Fatal(err)
	}
	var logged strings.Builder
	slog.New(slog.NewTextHandler(&logged, nil)).Info("boot", "key", key, "holder", holder)
	for _, text := range []string{
		fmt.Sprint(key), fmt.Sprintf("%v %+v %#v %s %q", holder, holder, holder, key, key), string(encoded), logged.String(),
	} {
		if strings.Contains(text, "very-secret") {
			t.Errorf("the key was printed: %s", text)
		}
	}
}

// TestTheScriptHasNothingThePolicyRefuses keeps the page at script-src 'self'.
func TestTheScriptHasNothingThePolicyRefuses(t *testing.T) {
	script := string(analytics.Script())
	for _, refused := range []string{"eval(", "new Function", "document.write", "innerHTML", ".style.", "setAttribute('style'", "javascript:"} {
		if strings.Contains(script, refused) {
			t.Errorf("the script has %q", refused)
		}
	}
}
