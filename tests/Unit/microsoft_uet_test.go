package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestMicrosoftUET(t *testing.T) {
	origins := []string{"https://bat.bing.com", "https://bat.bing.net"}
	holdDestination(t, destinationCase{
		key: "microsoft_uet", category: analytics.Advertising, field: "MicrosoftUETID",
		variables: map[string]string{"MICROSOFT_UET_ID": "12345678"},
		malformed: map[string]string{"MICROSOFT_UET_ID": "UET-12345678"},
		origins:   map[string][]string{"script-src": origins, "img-src": origins, "connect-src": origins},
	})
}
