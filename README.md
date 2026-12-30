# Arandu Analytics

Measurement and advertising tools for an [Arandu](https://arandu.io)
application, behind one question to the visitor and one small set of events.

- **One code turns a tool on.** Without it the tool does not exist: it is not
  asked about, not in the policy and not in the privacy policy's list.
- **Nothing loads before the visitor accepts**, by category: measurement and
  advertising. Refusing is as easy as accepting, and changing one's mind is one
  click. A new tool asks again.
- **No personal data leaves.** An event has no field for an e-mail, a telephone,
  a CPF or a name; an address that carries one is cleaned; the private area is
  excluded.
- **The Content-Security-Policy stays strict.** The origins of the tools that are
  on are added, and never `'unsafe-inline'` or `'unsafe-eval'`.

What each tool receives, writes and asks for, with the official source of every
fact, is in [docs/destinations.md](docs/destinations.md).

## Install

```sh
go get github.com/hyz-is/arandu-analytics
```

There is no table, no route and nothing to register.

## 1. The codes

```sh
APP_URL=https://example.com
# one tool per line; leave out the ones the product does not use
GOOGLE_ANALYTICS_ID=G-XXXXXXXXXX
GOOGLE_ADS_ID=AW-123456789
GOOGLE_ADS_LABEL_SIGN_UP=
GOOGLE_ADS_LABEL_CONTACT=
GOOGLE_ADS_LABEL_PURCHASE=
META_PIXEL_ID=123456789012345
META_CONVERSIONS_TOKEN=          # secret
META_TEST_EVENT_CODE=            # only while testing
TIKTOK_PIXEL_ID=C4XXXXXXXXXXXXXXXXXX
LINKEDIN_PARTNER_ID=123456
LINKEDIN_CONVERSION_SIGN_UP=
LINKEDIN_CONVERSION_CONTACT=
LINKEDIN_CONVERSION_PURCHASE=
CLARITY_PROJECT_ID=abcdefghij
MICROSOFT_UET_ID=12345678
CONTENTSQUARE_TAG_ID=abcdef1234567
OPENAI_ADS_PIXEL_ID=your-pixel-id
OPENAI_ADS_CONVERSIONS_KEY=
# destinations: environment
```

A code in the wrong format stops the application at boot, with the name of the
field.

## 2. Build it, once

In `bootstrap/app.go`, with the application's other services:

```go
cfg := analytics.FromEnv(os.Getenv)
cfg.PrivatePaths = []string{"/anunciante"}       // added to DefaultPrivatePaths
cfg.PublicPaths = []string{"/criar-conta/pronto"} // an exception under one of them
cfg.AllowedParameters = []string{"categoria"}     // the site's own, safe to tell

tools, err := analytics.New(cfg)
if err != nil {
	return nil, err
}
```

`tools.Headers()` goes with the application's global middleware. It adds to the
policy on every page outside the private area, and leaves the private area's
alone.

While shutting down, `tools.Close(ctx)` waits for the events still being sent.

## 3. Ask, once

At the end of the layout's body, on every page, the private area included:

```
{!! components.Consent(components.ConsentProps{Analytics: .Analytics, PolicyURL: "/privacidade#cookies"}) !!}
```

and, in the footer, the way back to the question:

```html
<button type="button" data-kyse-on-click="cookie-preferences">Preferências de cookies</button>
```

It draws nothing while no tool is on. The words are in `ConsentCopy`, in
Portuguese by default, and the colours are the project's own tokens.

## 4. Say what happened

From the handler where it happened, before the answer is written:

```go
err := tools.Track(w, r, analytics.Event{Name: analytics.SignUp})

err = tools.Track(w, r, analytics.Event{
	Name: analytics.Purchase, Order: "PED-1042", Item: "Plano Destaque",
	Amount: 4990, Currency: "BRL", // in the smallest unit: R$ 49,90
})
```

`Track` tells the conversions APIs from the server, in the background, and leaves
the event for the browser's tools in a cookie the next page reads. It survives a
redirect, and one that lands in the private area waits for the next public page.
The browser and the server send the same ID, so the platforms count one event.

For what only the page knows, such as a click on WhatsApp:

```html
<a href="https://wa.me/…" data-kyse-on-click="analytics-event" data-event="contact">WhatsApp</a>
```

or `arandu.analytics.track({ name: "contact" })` from a script, or
`components.Event` drawn in the page.

| event | when |
| --- | --- |
| `sign_up` | an account was created |
| `contact` | somebody got in touch: a form, a telephone, WhatsApp |
| `purchase` | a payment was confirmed; needs `Order`, `Item` and `Currency` |
| any other name | the application's own, for the tools that document one |

A page view is told by itself, YPY's navigation without a load included.

### A payment confirmed later

A webhook is not the visitor's request, so it has no cookie to read. Keep the
visitor with the order and hand it back:

```go
visitor, ok := tools.Visitor(r)       // at the checkout; false if not accepted
// … store visitor as JSON with the order, and delete it with the payment …
err := tools.Report(visitor, analytics.Event{Name: analytics.Purchase, …})
```

`Report` retries in memory. An application that cannot lose one across a restart
calls `Deliveries` and, from its own queue's job, `Deliver`: an error that wraps
`analytics.ErrRejected` is final, any other is worth another attempt.

## 5. Say it in the privacy policy

```
{!! components.Tools(components.ToolsProps{Analytics: .Analytics}) !!}
```

Every tool that is on, with what it is for, what it receives, the company, the
country and each cookie with its duration. `tools.Tools()` is the same list as
data. A policy drawn from it cannot name a tool that does not run.

## What the module decides about addresses

The tools want the address of the page, and an address can carry a person. Only
advertising parameters (`utm_*`, `gclid`, `fbclid` and the like), `page` and
`pagina`, and the names in `AllowedParameters` are kept. A part of the path that
reads as an e-mail, a CPF or a telephone becomes a hyphen.

Some tools read the address by themselves and cannot be told a clean one. Those
are not loaded on a page whose address had to be cleaned; an event of that page
waits for the next one. When a boosted navigation would take a loaded tool to
such an address, or into the private area, the browser loads the page instead.

## Testing

```sh
GOWORK=off go test -race ./...
```

No test calls a platform. The page's script runs in Node against a stand-in for
the page (`tests/Unit/testdata`); the test is skipped where `node` is not
installed, and fails there when `CI` is set.

## Licence

MIT. See [LICENSE.md](LICENSE.md).
