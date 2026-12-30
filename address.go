package analytics

import (
	"net/url"
	"regexp"
	"strings"
)

// The rules of this file are also in assets/analytics.js, which applies them to
// the address the browser is on. tests/Unit/testdata/addresses.json is run
// against both, so they cannot come to differ.

var (
	// advertisingParameter is a parameter an advertisement or a campaign link
	// adds, which is what the tools need to know where a visit came from.
	advertisingParameter = regexp.MustCompile(`^(utm_[a-z_]+|gclid|gbraid|wbraid|dclid|gclsrc|gad_[a-z]+|srsltid|_gl|fbclid|msclkid|ttclid|li_fat_id|oppref)$`)
	// pageParameter is a page number in a list.
	pageParameter = regexp.MustCompile(`^(page|pagina)$`)

	emailText = regexp.MustCompile(`[^\s@/?&=]+@[^\s@/?&=]+\.[^\s@/?&=]+`)
	cpfText   = regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-?\d{2}`)
	// longNumber is a run of digits as long as a CPF or a telephone, with or
	// without the country code, that stands on its own: the digits inside a
	// random identifier are not one. A CNPJ, which names a company, is longer.
	longNumber = regexp.MustCompile(`(^|[^0-9A-Za-z])\d{10,13}([^0-9A-Za-z]|$)`)
	separators = regexp.MustCompile(`[\s().+-]`)
	onlyDigits = regexp.MustCompile(`^\d{10,13}$`)
	plainHash  = regexp.MustCompile(`^[\w.:-]{0,64}$`)
)

// hasPersonalData reports an e-mail, a CPF or a telephone in a text.
func hasPersonalData(text string) bool {
	return emailText.MatchString(text) || cpfText.MatchString(text) ||
		longNumber.MatchString(text) || onlyDigits.MatchString(separators.ReplaceAllString(text, ""))
}

// parameterAllowed reports whether a parameter may be told to a tool. The value
// of an advertising parameter is an identifier the advertiser made, often a
// long number, so only an e-mail or a written CPF disqualifies it.
func (a *Analytics) parameterAllowed(name, value string) bool {
	if advertisingParameter.MatchString(name) {
		return !emailText.MatchString(value) && !cpfText.MatchString(value)
	}
	if pageParameter.MatchString(name) || contains(a.config.AllowedParameters, name) {
		return !hasPersonalData(value)
	}
	return false
}

// under reports whether path is prefix or below it, by whole segments.
func under(path, prefix string) bool {
	prefix = strings.TrimSuffix(prefix, "/")
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// Private reports whether path is in the area no tool runs on.
func (a *Analytics) Private(path string) bool {
	for _, prefix := range a.config.PublicPaths {
		if under(path, prefix) {
			return false
		}
	}
	for _, prefix := range a.private {
		if under(path, prefix) {
			return true
		}
	}
	return false
}

// CleanAddress is an address of the site as a tool may be told it: the
// parameters that are not allowed and the fragment are gone, and a part of the
// path that carries an e-mail, a CPF or a telephone is replaced by a hyphen.
// clean reports that nothing had to be removed.
func (a *Analytics) CleanAddress(raw string) (address string, clean bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	clean = plainHash.MatchString(u.Fragment) && !hasPersonalData(u.Fragment) && u.User == nil

	segments := strings.Split(u.EscapedPath(), "/")
	for i, segment := range segments {
		text, err := url.PathUnescape(segment)
		if err != nil || hasPersonalData(text) {
			segments[i], clean = "-", false
		}
	}

	kept := []string{}
	for _, pair := range strings.Split(u.RawQuery, "&") {
		if pair == "" {
			continue
		}
		rawName, rawValue, _ := strings.Cut(pair, "=")
		name, nameErr := url.QueryUnescape(rawName)
		value, valueErr := url.QueryUnescape(rawValue)
		if nameErr != nil || valueErr != nil || !a.parameterAllowed(name, value) {
			clean = false
			continue
		}
		kept = append(kept, pair)
	}

	address = strings.Join(segments, "/")
	if u.Host != "" {
		address = u.Scheme + "://" + u.Host + address
	}
	if len(kept) > 0 {
		address += "?" + strings.Join(kept, "&")
	}
	return address, clean
}
