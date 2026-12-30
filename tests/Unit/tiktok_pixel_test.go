package unit_test

import (
	"testing"

	"github.com/hyz-is/arandu-analytics"
)

func TestTikTokPixel(t *testing.T) {
	origins := []string{"https://analytics.tiktok.com", "https://analytics-ipv6.tiktokw.us", "https://ads.tiktok.com"}
	holdDestination(t, destinationCase{
		key: "tiktok_pixel", category: analytics.Advertising, field: "TikTokPixelID",
		variables: map[string]string{"TIKTOK_PIXEL_ID": "C4ABCDEFGHIJKLMNOPQR"},
		malformed: map[string]string{"TIKTOK_PIXEL_ID": "c4abc"},
		origins: map[string][]string{
			"script-src": origins, "img-src": origins, "connect-src": origins, "frame-src": {"bytedance:", "sslocal:"},
		},
	})
}
