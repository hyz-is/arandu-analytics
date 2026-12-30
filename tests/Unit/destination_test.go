package unit_test

import (
	"encoding/base64"
	"encoding/json"
	"html"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hyz-is/arandu-analytics"
	"github.com/hyz-is/arandu-analytics/components"
)

// destinationCase is what every tool is held to.
type destinationCase struct {
	key string
	// variables turn it on, and malformed is the same with a mistake.
	variables map[string]string
	malformed map[string]string
	// field is what the error of the mistake names.
	field    string
	category analytics.Category
	// origins is exactly what it adds to the policy.
	origins map[string][]string
	// secret is a value that must not reach the page.
	secret string
	// server is a tool with no script.
	server bool
}

// withBase adds what every conversions API needs.
func withBase(variables map[string]string) map[string]string {
	out := map[string]string{"APP_URL": "https://site.example"}
	maps.Copy(out, variables)
	return out
}

// find is the tool of the list with that key.
func find(t *testing.T, a *analytics.Analytics, key string) analytics.Tool {
	t.Helper()
	for _, tool := range a.Tools() {
		if tool.Key == key {
			return tool
		}
	}
	t.Fatalf("%s is not in the list: %+v", key, a.Tools())
	return analytics.Tool{}
}

// holdDestination holds what is the same for every tool: its code, its place in
// the list, its origins and nothing else in the policy, and its script.
func holdDestination(t *testing.T, c destinationCase) {
	t.Helper()
	a := build(t, analytics.FromEnv(environment(withBase(c.variables))))
	tool := find(t, a, c.key)

	if tool.Category != c.category || !a.Uses(c.category) {
		t.Errorf("category = %q, want %q", tool.Category, c.category)
	}
	for field, value := range map[string]string{
		"Name": tool.Name, "Company": tool.Company, "Country": tool.Country, "Purpose": tool.Purpose, "Data": tool.Data,
	} {
		if strings.TrimSpace(value) == "" {
			t.Errorf("%s is empty, and the privacy policy prints it", field)
		}
	}
	if !strings.HasPrefix(tool.PrivacyURL, "https://") {
		t.Errorf("PrivacyURL = %q", tool.PrivacyURL)
	}
	if tool.Server != c.server || (len(tool.Cookies) == 0) != c.server {
		t.Errorf("Server = %v with %d cookies", tool.Server, len(tool.Cookies))
	}
	for _, cookie := range tool.Cookies {
		if cookie.Name == "" || cookie.Duration == "" {
			t.Errorf("a cookie without a name or a duration: %+v", cookie)
		}
	}

	if _, err := analytics.New(analytics.FromEnv(environment(withBase(c.malformed)))); err == nil || !strings.Contains(err.Error(), c.field) {
		t.Errorf("a malformed code: err = %v, want one that names %s", err, c.field)
	} else if c.secret != "" && strings.Contains(err.Error(), c.secret) {
		t.Errorf("the error carries the key: %v", err)
	}

	// The list of the policy: what the tool adds, and nothing else.
	alone := c.variables
	added := map[string][]string{}
	base := parsePolicy(sitePolicy)
	for directive, sources := range parsePolicy(build(t, analytics.FromEnv(environment(withBase(alone)))).Policy(sitePolicy)) {
		for _, source := range sources {
			if !slices.Contains(base[directive], source) && source != "'self'" {
				added[directive] = append(added[directive], source)
			}
		}
	}
	if len(added) != len(c.origins) {
		t.Errorf("the policy gained %v, want %v", added, c.origins)
	}
	for directive, sources := range c.origins {
		if !slices.Equal(added[directive], sources) {
			t.Errorf("%s gained %v, want %v", directive, added[directive], sources)
		}
	}

	page := string(components.Consent(components.ConsentProps{Analytics: a}))
	if c.secret != "" && strings.Contains(page, c.secret) {
		t.Error("the key is in the page")
	}
	if strings.Contains(html.UnescapeString(page), `"key":"`+c.key+`"`) == c.server {
		t.Errorf("in the page's tools: %v", !c.server)
	}
	if !strings.Contains(html.UnescapeString(page), tool.Name) {
		t.Errorf("the question does not name %s", tool.Name)
	}
	policy := html.UnescapeString(string(components.Tools(components.ToolsProps{Analytics: a})))
	for _, want := range []string{tool.Name, tool.Company, tool.Country, tool.Purpose, tool.Data, tool.PrivacyURL} {
		if !strings.Contains(policy, want) {
			t.Errorf("the list does not print %q", want)
		}
	}

	defined := strings.Contains(string(analytics.Script()), "analytics.define('"+c.key+"'")
	if defined == c.server {
		t.Errorf("a script defines %s: %v", c.key, defined)
	}
	guide, err := os.ReadFile(filepath.Join(packageRoot(t), "docs", "destinations.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(guide), "\n## "+tool.Name+"\n") {
		t.Errorf("docs/destinations.md has no section named %s", tool.Name)
	}
	readme, err := os.ReadFile(filepath.Join(packageRoot(t), "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for variable := range c.variables {
		if !strings.Contains(string(readme), variable+"=") {
			t.Errorf("README.md does not name %s", variable)
		}
	}
}

func parsePolicy(policy string) map[string][]string {
	out := map[string][]string{}
	for _, part := range strings.Split(policy, ";") {
		if fields := strings.Fields(part); len(fields) > 0 {
			out[fields[0]] = fields[1:]
		}
	}
	return out
}

// measured is an application with one tool, of measurement.
func measured(t *testing.T) *analytics.Analytics {
	t.Helper()
	return build(t, analytics.Config{BaseURL: "https://site.example", GoogleAnalyticsID: "G-TEST1234"})
}

// consent is a request with the visitor's answer to the tools of a.
func consent(t *testing.T, a *analytics.Analytics, method, target, answer string) *http.Request {
	t.Helper()
	r := httptest.NewRequest(method, target, nil)
	if answer != "" {
		version, _ := a.ClientProps()["version"].(string)
		r.AddCookie(&http.Cookie{Name: a.ConsentCookie().Name, Value: version + "." + answer})
	}
	return r
}

func TestThePolicyIsWidenedOnTheWayOut(t *testing.T) {
	a := measured(t)
	const origin = "https://www.googletagmanager.com"
	serve := func(target string, write http.HandlerFunc) http.Header {
		answer := httptest.NewRecorder()
		a.Headers()(write).ServeHTTP(answer, httptest.NewRequest(http.MethodGet, target, nil))
		return answer.Result().Header
	}
	policy := func(w http.ResponseWriter) { w.Header().Set("Content-Security-Policy", sitePolicy) }

	for name, write := range map[string]http.HandlerFunc{
		"by Write":       func(w http.ResponseWriter, _ *http.Request) { policy(w); _, _ = w.Write([]byte("ok")) },
		"by WriteHeader": func(w http.ResponseWriter, _ *http.Request) { policy(w); w.WriteHeader(http.StatusNotFound) },
		"by Flush":       func(w http.ResponseWriter, _ *http.Request) { policy(w); w.(http.Flusher).Flush() },
	} {
		got := parsePolicy(serve("/planos", write).Get("Content-Security-Policy"))
		if !slices.Contains(got["script-src"], origin) || got["script-src"][0] != "'self'" {
			t.Errorf("%s: script-src = %v", name, got["script-src"])
		}
		if !slices.Equal(got["object-src"], []string{"'none'"}) || !slices.Equal(got["style-src"], []string{"'self'"}) {
			t.Errorf("%s: another directive changed: %v", name, got)
		}
	}
	page := func(w http.ResponseWriter, _ *http.Request) { policy(w); _, _ = w.Write([]byte("ok")) }
	if got := serve("/painel/planos", page).Get("Content-Security-Policy"); got != sitePolicy {
		t.Errorf("the private area's policy changed: %q", got)
	}
	if got := serve("/", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }); got.Get("Content-Security-Policy") != "" {
		t.Error("a policy appeared where there was none")
	}
}

func TestThePolicyIsNeverLoosenedMoreThanTheTools(t *testing.T) {
	a := measured(t)
	if got := a.Policy("script-src 'none'; img-src 'self'"); !strings.Contains(got, "script-src 'none'") {
		t.Errorf("a closed directive was opened: %q", got)
	}
	// connect-src was governed by default-src, whose sources stay.
	if got := parsePolicy(a.Policy("default-src 'self' https://cdn.example"))["connect-src"]; !slices.Contains(got, "'self'") || !slices.Contains(got, "https://cdn.example") {
		t.Errorf("connect-src lost what default-src gave it: %v", got)
	}
	once := a.Policy(sitePolicy)
	if twice := a.Policy(once); twice != once {
		t.Errorf("widening twice is not widening once:\n%s\n%s", once, twice)
	}
	if strings.Contains(once, "unsafe") {
		t.Errorf("the policy has an unsafe source: %q", once)
	}
}

func TestTheChoiceIsReadFromTheVisitorsCookie(t *testing.T) {
	a := measured(t)
	for answer, want := range map[string]analytics.Choice{
		"":      {},
		"m1.a0": {Decided: true, Measurement: true},
		"m0.a0": {Decided: true},
		"m1.a1": {Decided: true, Measurement: true, Advertising: true},
		"m2.a1": {}, "m1": {}, "m1.a1.x": {},
	} {
		if got := a.Choice(consent(t, a, http.MethodGet, "/", answer)); got != want {
			t.Errorf("%q: Choice = %+v, want %+v", answer, got, want)
		}
	}
	other := httptest.NewRequest(http.MethodGet, "/", nil)
	other.AddCookie(&http.Cookie{Name: a.ConsentCookie().Name, Value: "ffffffff.m1.a1"})
	if got := a.Choice(other); got.Decided || got.Accepts(analytics.Measurement) {
		t.Errorf("an answer about another list counts: %+v", got)
	}
}

func TestTrackLeavesTheEventForTheBrowser(t *testing.T) {
	a := measured(t)
	purchase := analytics.Event{Name: analytics.Purchase, Order: "PED-1", Item: "Plano à vista", Amount: 4990, Currency: "BRL"}
	for _, answer := range []string{"", "m0.a0", "m0.a1"} {
		w := httptest.NewRecorder()
		if err := a.Track(w, consent(t, a, http.MethodPost, "/checkout", answer), purchase); err != nil {
			t.Fatal(err)
		}
		if cookies := w.Result().Cookies(); len(cookies) != 0 {
			t.Errorf("%q: a cookie was written without a yes: %v", answer, cookies)
		}
	}

	w := httptest.NewRecorder()
	if err := a.Track(w, consent(t, a, http.MethodPost, "/checkout", "m1.a0"), purchase); err != nil {
		t.Fatal(err)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !strings.HasPrefix(cookies[0].Name, "analytics_event_") || !cookies[0].Secure || cookies[0].HttpOnly || cookies[0].Path != "/" {
		t.Fatalf("cookies = %+v", cookies)
	}
	body, err := base64.RawURLEncoding.DecodeString(cookies[0].Value)
	if err != nil {
		t.Fatal(err)
	}
	var got analytics.Event
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	purchase.ID = purchase.Order
	if got != purchase {
		t.Errorf("the browser is left %+v, want %+v", got, purchase)
	}
	if err := a.Track(w, consent(t, a, http.MethodPost, "/", ""), analytics.Event{Name: "Not Valid"}); err == nil {
		t.Error("an event that is not valid was accepted from a visitor who did not choose")
	}
}

// TestTheQuestionTreatsBothAnswersAlike holds what makes the choice free:
// refusing takes the same gesture, on the same kind of button, as accepting.
func TestTheQuestionTreatsBothAnswersAlike(t *testing.T) {
	page := string(components.Consent(components.ConsentProps{Analytics: measured(t), PolicyURL: "/privacidade#cookies"}))
	button := func(action string) string {
		found := regexp.MustCompile(`(?s)<button[^>]*data-consent="` + action + `"[^>]*>`).FindString(page)
		if found == "" {
			t.Fatalf("no button %s in %s", action, page)
		}
		return strings.ReplaceAll(found, action, "")
	}
	if accept, reject := button("accept"), button("reject"); accept != reject {
		t.Errorf("the two answers are drawn differently:\n%s\n%s", accept, reject)
	}
	for _, want := range []string{"hidden", `href="/privacidade#cookies"`, `data-category="measurement"`, "analytics.js", "Recusar", "Aceitar"} {
		if !strings.Contains(page, want) {
			t.Errorf("the question does not have %q", want)
		}
	}
	if strings.Contains(page, `data-category="advertising"`) {
		t.Error("it asks about advertising with no such tool on")
	}
	for _, refused := range []string{"style=", "onclick=", "<script>"} {
		if strings.Contains(page, refused) {
			t.Errorf("the question has %q, which the policy refuses", refused)
		}
	}
	if boxes := regexp.MustCompile(`(?s)<input[^>]*data-category[^>]*>`).FindAllString(page, -1); len(boxes) != 1 || strings.Contains(boxes[0], "checked") {
		t.Errorf("a switch starts on: %v", boxes)
	}
}

// TestTheConfigurationIsNotSharedBetweenCallers keeps a caller that changes the
// list from changing it for the next one.
func TestTheConfigurationIsNotSharedBetweenCallers(t *testing.T) {
	a := measured(t)
	a.Tools()[0].Cookies[0].Name = "changed"
	if a.Tools()[0].Cookies[0].Name == "changed" {
		t.Error("the list is shared")
	}
}
