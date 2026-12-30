package analytics

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Config is the account codes of the tools and the rules of the site. The zero
// value is valid and turns everything off.
type Config struct {
	// BaseURL is the site's own origin, "https://example.com". It is required
	// when a conversions API is on, because the page an event happened on is
	// part of what those APIs ask for and the Host header is written by
	// whoever sent the request.
	BaseURL string

	// CookieName is the cookie the choice is kept in. Empty is
	// DefaultCookieName.
	CookieName string
	// ConsentDays is how long the choice is kept before it is asked again.
	// Zero is DefaultConsentDays; the most is 365.
	ConsentDays int

	// PrivatePaths are the addresses, and everything under them, where no tool
	// runs: the signed-in area, the administration, the password and code
	// screens. They are added to DefaultPrivatePaths.
	PrivatePaths []string
	// PublicPaths are exceptions under a private path, for a page that shows
	// nothing personal and has to be measured, such as "/criar-conta/pronto".
	PublicPaths []string
	// AllowedParameters are the query parameters of the site's own addresses
	// that may be told to a tool, such as "categoria". Advertising parameters
	// and page numbers are always allowed; any other parameter is removed.
	AllowedParameters []string

	// Client sends the conversions APIs' requests. Nil is a client with a 15
	// second timeout. Redirects are never followed, whatever it says.
	Client *http.Client
	// Logger receives the deliveries that failed, by tool, event name and
	// status. Nil is slog.Default().
	Logger *slog.Logger

	// The account codes, one tool each. Empty leaves the tool off.
	//
	// destinations: fields
	// GoogleAnalyticsID is the measurement ID of Google Analytics 4: "G-…".
	GoogleAnalyticsID string
	// GoogleAds is the account and the conversions of Google Ads.
	GoogleAds GoogleAds
	// MetaPixelID is the Meta pixel's ID, all digits.
	MetaPixelID string
	// MetaConversionsToken turns on Meta's Conversions API, for the same pixel.
	MetaConversionsToken Secret
	// MetaTestEventCode shows the events in Events Manager's test screen. Meta
	// uses them as real ones all the same, so production leaves it empty.
	MetaTestEventCode string
	// TikTokPixelID is the TikTok pixel's ID.
	TikTokPixelID string
	// LinkedIn is the account and the conversions of LinkedIn's Insight Tag.
	LinkedIn LinkedIn
	// ClarityProjectID is Microsoft Clarity's project ID.
	ClarityProjectID string
	// MicrosoftUETID is Microsoft Advertising's UET tag ID.
	MicrosoftUETID string
	// ContentsquareTagID is Contentsquare's tag ID. Hotjar's new accounts are
	// made there.
	ContentsquareTagID string
	// OpenAIPixelID is the pixel ID of the advertisements in ChatGPT.
	OpenAIPixelID string
	// OpenAIConversionsKey turns on OpenAI's Conversions API, for the same pixel.
	OpenAIConversionsKey Secret
}

const (
	// DefaultCookieName is the cookie the choice is kept in.
	DefaultCookieName = "cookie_consent"
	// DefaultConsentDays is how long a choice is kept.
	DefaultConsentDays = 180
)

// DefaultPrivatePaths are the addresses no tool runs on, with everything under
// them. "/conta" covers "/conta" and "/conta/senha", and not "/contato".
func DefaultPrivatePaths() []string {
	return []string{
		"/painel", "/conta", "/minha-conta", "/admin", "/dashboard", "/account", "/settings",
		"/acessar-conta", "/criar-conta", "/recuperar-senha", "/confirmar-senha", "/sair",
		"/auth", "/login", "/register", "/logout", "/password", "/forgot-password", "/reset-password",
	}
}

// FromEnv reads the account codes from the variables named in the README. get
// is os.Getenv, or the application's own reader.
func FromEnv(get func(string) string) Config {
	env := func(name string) string { return strings.TrimSpace(get(name)) }
	c := Config{BaseURL: env("APP_URL")}
	c.GoogleAnalyticsID = env("GOOGLE_ANALYTICS_ID")
	c.GoogleAds = GoogleAds{ID: env("GOOGLE_ADS_ID"), Labels: byEvent(env, "GOOGLE_ADS_LABEL")}
	c.MetaPixelID = env("META_PIXEL_ID")
	c.MetaConversionsToken = Secret(env("META_CONVERSIONS_TOKEN"))
	c.MetaTestEventCode = env("META_TEST_EVENT_CODE")
	c.TikTokPixelID = env("TIKTOK_PIXEL_ID")
	c.LinkedIn = LinkedIn{PartnerID: env("LINKEDIN_PARTNER_ID"), Conversions: byEvent(env, "LINKEDIN_CONVERSION")}
	c.ClarityProjectID = env("CLARITY_PROJECT_ID")
	c.MicrosoftUETID = env("MICROSOFT_UET_ID")
	c.ContentsquareTagID = env("CONTENTSQUARE_TAG_ID")
	c.OpenAIPixelID = env("OPENAI_ADS_PIXEL_ID")
	c.OpenAIConversionsKey = Secret(env("OPENAI_ADS_CONVERSIONS_KEY"))
	// destinations: environment
	return c
}

// byEvent reads one variable per product event: prefix_SIGN_UP,
// prefix_CONTACT and prefix_PURCHASE. The ones that are empty are left out.
func byEvent(env func(string) string, prefix string) map[string]string {
	out := map[string]string{}
	for _, name := range []string{SignUp, Contact, Purchase} {
		if value := env(prefix + "_" + strings.ToUpper(name)); value != "" {
			out[name] = value
		}
	}
	return out
}

var (
	cookieName    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	parameterName = regexp.MustCompile(`^[A-Za-z0-9_.\[\]-]{1,64}$`)
)

// check reports everything wrong with the settings that are not an account
// code.
func (c Config) check() []error {
	var errs []error
	if !cookieName.MatchString(c.CookieName) {
		errs = append(errs, fmt.Errorf("CookieName %q is not a cookie name", c.CookieName))
	}
	if c.ConsentDays < 1 || c.ConsentDays > 365 {
		errs = append(errs, fmt.Errorf("ConsentDays is %d, want 1 to 365", c.ConsentDays))
	}
	for _, path := range append(append([]string{}, c.PrivatePaths...), c.PublicPaths...) {
		if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#*") {
			errs = append(errs, fmt.Errorf("path %q has to start with / and carry no ?, # or *", path))
		}
	}
	for _, name := range c.AllowedParameters {
		if !parameterName.MatchString(name) {
			errs = append(errs, fmt.Errorf("AllowedParameters has %q, which is not a parameter name", name))
		}
	}
	if c.BaseURL != "" {
		if _, err := origin(c.BaseURL); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// origin is the scheme and host of an address of the site.
func origin(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return "", errors.New("BaseURL has to be the site's origin, such as https://example.com")
	}
	return u.Scheme + "://" + u.Host, nil
}

// malformed is the error of a code that is not in the format its tool gives.
func malformed(field, value, want string) error {
	return fmt.Errorf("%s %q is not %s", field, value, want)
}
