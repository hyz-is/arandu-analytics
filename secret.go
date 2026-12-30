package analytics

import "log/slog"

// redacted is what a Secret prints as.
const redacted = "[redacted]"

// Secret is a key that must not reach a log, an error or a page. Every way of
// printing it writes [redacted]; string(s) is the one way to read it, and this
// package does so only to write the request it authorizes.
type Secret string

// String is [redacted], or empty when there is no key.
func (s Secret) String() string {
	if s == "" {
		return ""
	}
	return redacted
}

// GoString is what %#v prints.
func (s Secret) GoString() string { return `"` + s.String() + `"` }

// LogValue is what log/slog writes.
func (s Secret) LogValue() slog.Value { return slog.StringValue(s.String()) }

// MarshalText is what encoding/json writes, as a value and as a map key.
func (s Secret) MarshalText() ([]byte, error) { return []byte(s.String()), nil }
