//go:build kyse

package components

import (
	kyse "github.com/arandu-io/kyse/components"

	"github.com/hyz-is/arandu-analytics"
)

@go
// EventBehavior is the name the behaviour of an event drawn in a page is
// registered under with arandu.ui.define.
const EventBehavior = "analytics-event"

// EventProps is an event told by the page that shows it, for one the page is
// the only one to know. An event a handler caused is told with
// Analytics.Track, which needs nothing in the page.
//
// It draws an empty hidden element. The Event's ID is what keeps a page opened
// twice from telling it twice, so an event that belongs to a record carries an
// ID made from the record.
type EventProps struct {
	Event analytics.Event
}

// Attrs are the element's attributes.
func (p EventProps) Attrs() map[string]string {
	return kyse.ComponentProps{Behavior: kyse.Behavior{Name: EventBehavior, Props: map[string]any{
		"name": p.Event.Name, "id": p.Event.ID, "amount": p.Event.Amount,
		"currency": p.Event.Currency, "order": p.Event.Order, "item": p.Event.Item,
	}}}.RootAttrs()
}
@endgo

<span
	hidden
	@attributes(.Attrs())
></span>
