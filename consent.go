package analytics

import (
	"net/http"
	"strings"
)

// Choice is what a visitor decided. The zero value is a visitor who has not
// decided, for whom nothing runs.
type Choice struct {
	// Decided reports an answer to the list of tools that is on today. An
	// answer to another list does not count, and the question is asked again.
	Decided     bool
	Measurement bool
	Advertising bool
}

// Accepts reports whether the visitor accepted the category.
func (c Choice) Accepts(category Category) bool {
	switch category {
	case Measurement:
		return c.Decided && c.Measurement
	case Advertising:
		return c.Decided && c.Advertising
	}
	return false
}

// Choice reads the visitor's decision from the request's cookie, which the
// page's script writes as "<version>.m1.a0".
func (a *Analytics) Choice(r *http.Request) Choice {
	if a == nil {
		return Choice{}
	}
	cookie, err := r.Cookie(a.config.CookieName)
	if err != nil {
		return Choice{}
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 3 || parts[0] != a.version ||
		(parts[1] != "m0" && parts[1] != "m1") || (parts[2] != "a0" && parts[2] != "a1") {
		return Choice{}
	}
	return Choice{Decided: true, Measurement: parts[1] == "m1", Advertising: parts[2] == "a1"}
}
