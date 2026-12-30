// Package analytics loads an application's measurement and advertising tools
// after the visitor accepts them, and tells every one of them the same few
// things the product did: a page was seen, an account was created, somebody
// got in touch, something was bought.
//
// The application configures the account codes, one per tool. A tool without a
// code does not exist: it is not asked about, its origins are not in the
// Content-Security-Policy, and the list the privacy policy is drawn from does
// not name it.
//
//	a, err := analytics.New(analytics.FromEnv(os.Getenv))
//
// # The three pieces a page needs
//
//   - Headers, the middleware that adds to the policy the origins of the tools
//     that are on, on the pages where they may run;
//   - components.Consent, the question, drawn once in the layout;
//   - Track, called where the thing happened, and components.Event or
//     arandu.analytics.event where it is only known to the page.
//
// # What it never does
//
// Nothing of a third party loads, and no cookie is written, before the visitor
// accepts the category the tool belongs to. No e-mail, telephone, CPF, name or
// form content is sent to anyone, hashed or not: an Event has no field that
// could carry one, and an address that carries one is cleaned, or the tools
// that cannot be told a clean address are not loaded on that page. The private
// area of the product is excluded by default.
package analytics
