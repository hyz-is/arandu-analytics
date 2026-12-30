package analytics

// Category is what a visitor accepts or refuses: every tool belongs to one.
type Category string

const (
	// Measurement is knowing how the site is used: visits, pages, recordings.
	Measurement Category = "measurement"
	// Advertising is measuring advertisements and showing them to people who
	// visited.
	Advertising Category = "advertising"
)

// Tool is one tool that is on, in the words a privacy policy needs. The text
// is in Portuguese, the language of the pages that print it.
type Tool struct {
	// Key identifies the tool: "google_analytics".
	Key string
	// Name is what the tool is called: "Google Analytics 4".
	Name string
	// Category is the choice it depends on.
	Category Category
	// Company receives the data, and Country is where that company is.
	Company string
	Country string
	// Purpose is what the site uses it for, and Data what it receives.
	Purpose string
	Data    string
	// Cookies are what it writes in the browser. A tool that runs on the
	// server writes none.
	Cookies []Cookie
	// PrivacyURL is the company's own privacy policy.
	PrivacyURL string
	// Server reports that the data leaves from the application's server, and
	// not from the visitor's browser.
	Server bool
}

// Cookie is one cookie, or one entry of the browser's storage.
type Cookie struct {
	// Name is the cookie's name; one ending in * is a prefix.
	Name string
	// Duration is how long it lasts, as the tool publishes it.
	Duration string
	// ThirdParty is a cookie on the company's own domain, which the site can
	// neither read nor delete.
	ThirdParty bool
}

// NotPublished is what the list says where a company publishes nothing: how long
// a cookie lasts, or the country where the data is kept.
const NotPublished = "não informado pela empresa"

// destination is one tool this package knows how to run. Adding a tool is one
// of these in a file of its own, one line in destinations and, when it runs in
// the browser, one script in assets/destinations registered under the same key.
type destination struct {
	tool Tool
	// on reports whether its code is configured.
	on func(Config) bool
	// check reports what is wrong with its codes. It is asked only when on.
	check func(Config) []error
	// options are what its script is given: public codes and nothing secret.
	// Nil is a tool with no script.
	options func(Config) map[string]any
	// policy is what the page has to allow, by directive.
	policy map[string][]string
	// server is how its events are sent from the application, or nil.
	server *serverSide
}

// destinations is every tool, in the order they are listed to a visitor.
var destinations = []destination{
	googleAnalytics,
	googleAds,
	metaPixel,
	metaConversions,
	tiktokPixel,
	linkedinInsight,
	microsoftClarity,
	microsoftUET,
	contentsquare,
	openAIAds,
	openAIConversions,
	// destinations: registry
}
