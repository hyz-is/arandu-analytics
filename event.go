package analytics

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// The events of the product. Each tool is told them under the name it gives
// them; see docs/destinations.md. Any other name is an event of the
// application's own, sent to the tools that document one.
const (
	// SignUp is an account that was created.
	SignUp = "sign_up"
	// Contact is somebody getting in touch: a form sent, a click on a
	// telephone or on WhatsApp.
	Contact = "contact"
	// Purchase is a payment that was confirmed.
	Purchase = "purchase"
)

// PageView is told by the page's script, once per page, and is refused as the
// name of an Event.
const PageView = "page_view"

// Event is one thing that happened. It has no field for who did it: the tools
// recognise their own visitor by their own cookie, and nothing here identifies
// a person.
type Event struct {
	// Name is SignUp, Contact, Purchase, or a name of the application's own:
	// lower-case letters, digits and underscores, starting with a letter, up
	// to 40.
	Name string `json:"name"`
	// ID names this one occurrence. The same ID sent again, or sent by the
	// browser and by the server, is counted once by the tools that compare
	// them. Empty is the Order when there is one, and a random one otherwise.
	ID string `json:"id,omitempty"`
	// Amount is the value in the currency's smallest unit: 4990 is R$ 49,90.
	Amount int64 `json:"amount,omitempty"`
	// Currency is the three-letter code of ISO 4217. It is required with an
	// Amount and on a Purchase.
	Currency string `json:"currency,omitempty"`
	// Order is the product's own number for a Purchase, and is required on
	// one: it is what keeps a page opened twice from being two sales.
	Order string `json:"order,omitempty"`
	// Item is what was bought, "Plano Destaque". Required on a Purchase.
	Item string `json:"item,omitempty"`
}

var (
	eventName    = regexp.MustCompile(`^[a-z]([a-z0-9_]{0,38}[a-z0-9])?$`)
	eventID      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)
)

// reservedNames are prefixes and names a tool keeps for itself.
var reservedNames = regexp.MustCompile(`^(ga_|google_|firebase_|gtag\.)|^(page_view|session_start|first_visit|user_engagement|conversion)$`)

// Validate reports what is wrong with the event, an identifier that reads as
// personal data included.
func (e Event) Validate() error {
	var errs []error
	if !eventName.MatchString(e.Name) || reservedNames.MatchString(e.Name) {
		errs = append(errs, fmt.Errorf("name %q is not an event name", e.Name))
	}
	if e.ID != "" && !eventID.MatchString(e.ID) {
		errs = append(errs, errors.New("the ID takes letters, digits, periods, hyphens and underscores, up to 64"))
	}
	if e.Order != "" && !eventID.MatchString(e.Order) {
		errs = append(errs, errors.New("the Order takes letters, digits, periods, hyphens and underscores, up to 64"))
	}
	if e.Amount < 0 {
		errs = append(errs, errors.New("the Amount is negative"))
	}
	if e.Currency != "" && !currencyCode.MatchString(e.Currency) {
		errs = append(errs, fmt.Errorf("currency %q is not a three-letter code", e.Currency))
	}
	if e.Amount != 0 && e.Currency == "" {
		errs = append(errs, errors.New("an Amount needs its Currency"))
	}
	if len(e.Item) > 100 {
		errs = append(errs, errors.New("the Item is longer than 100 bytes"))
	}
	if e.Name == Purchase && (e.Currency == "" || e.Order == "" || e.Item == "") {
		errs = append(errs, errors.New("a purchase needs its Currency, Order and Item"))
	}
	// An order number is often a long number, so only a written CPF is refused
	// in an identifier: the characters it takes leave no room for an e-mail.
	if cpfText.MatchString(e.ID) || cpfText.MatchString(e.Order) || hasPersonalData(e.Item) {
		errs = append(errs, errors.New("the ID, the Order or the Item reads as an e-mail, a CPF or a telephone"))
	}
	if len(errs) > 0 {
		return fmt.Errorf("analytics: event: %w", errors.Join(errs...))
	}
	return nil
}

// NewEventID is a random identifier for one occurrence.
func NewEventID() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:]) // never fails: crypto/rand ends the program instead
	return hex.EncodeToString(raw[:])
}

// identified is the event with an ID.
func (e Event) identified() Event {
	if e.ID == "" {
		e.ID = e.Order
	}
	if e.ID == "" {
		e.ID = NewEventID()
	}
	return e
}

// decimals is how many digits a currency's smallest unit is of its unit: two,
// except for the ones listed (ISO 4217).
func decimals(currency string) int {
	switch currency {
	case "BIF", "CLP", "DJF", "GNF", "ISK", "JPY", "KMF", "KRW", "PYG", "RWF", "UGX", "UYI", "VND", "VUV", "XAF", "XOF", "XPF":
		return 0
	case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND":
		return 3
	}
	return 2
}

// value is the amount in the currency's unit, written exactly: 4990 BRL is
// 49.90. It is a json.Number so no float is involved.
func (e Event) value() json.Number {
	places := decimals(e.Currency)
	digits := strconv.FormatInt(e.Amount, 10)
	if places == 0 {
		return json.Number(digits)
	}
	if missing := places + 1 - len(digits); missing > 0 {
		digits = strings.Repeat("0", missing) + digits
	}
	return json.Number(digits[:len(digits)-places] + "." + digits[len(digits)-places:])
}

// eventCookiePrefix starts the name of the cookie an event waits for the
// browser in.
const eventCookiePrefix = "analytics_event_"

// eventCookieSeconds is how long it waits: long enough for the next page of a
// person who was sent to their panel first.
const eventCookieSeconds = 24 * 60 * 60

// Track tells every tool that something happened, from the handler where it
// happened. It is one call for the whole event:
//
//   - the conversions APIs are told from the server, in the background;
//   - the browser's tools are told by the next page the visitor sees, through
//     a cookie the page's script reads and deletes. It survives a redirect,
//     and an event that happens on the way to the private area waits for the
//     next public page.
//
// Nothing is sent, and no cookie is written, for a visitor who did not accept.
// Call it before the answer is written. An error is an event that is not valid,
// which is a mistake in the code and never in what the visitor did.
func (a *Analytics) Track(w http.ResponseWriter, r *http.Request, e Event) error {
	e = e.identified()
	if err := e.Validate(); err != nil {
		return err
	}
	if !a.On() {
		return nil
	}
	choice := a.Choice(r)
	if visitor, ok := a.Visitor(r); ok {
		if err := a.Report(visitor, e); err != nil {
			return err
		}
	}
	if !a.browserAccepts(choice) {
		return nil
	}
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: eventCookiePrefix + NewEventID()[:8], Value: base64.RawURLEncoding.EncodeToString(body),
		Path: "/", MaxAge: eventCookieSeconds, SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil || strings.HasPrefix(a.origin, "https://"),
	})
	return nil
}

// browserAccepts reports whether a tool that runs in the browser was accepted.
func (a *Analytics) browserAccepts(choice Choice) bool {
	for _, d := range a.active {
		if d.options != nil && choice.Accepts(d.tool.Category) {
			return true
		}
	}
	return false
}
