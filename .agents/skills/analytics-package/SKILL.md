---
name: analytics-package
description: Install, wire and use Arandu Analytics (Google Analytics, Google Ads, Meta, TikTok, LinkedIn, Clarity, Microsoft Ads, Contentsquare/Hotjar and ChatGPT Ads behind one cookie question) in an Arandu application. Use when the request is to "add Google Analytics", "add the Meta pixel", "track conversions", "add a cookie banner", "LGPD consent", "conversion tracking", "tracking pixel", "go get github.com/hyz-is/arandu-analytics", "the banner does not appear", "the pixel does not fire", "Refused to load the script googletagmanager", "the purchase is counted twice", or when a project's go.mod already requires github.com/hyz-is/arandu-analytics. Covers the codes, the middleware, the question in the layout, the events, the privacy policy and the symptom of each missing piece.
license: MIT
metadata:
  audience: app
---

# Using Arandu Analytics

```sh
go get github.com/hyz-is/arandu-analytics
```

Six lines, each one somebody writes. Do not write a script tag of a tool, a cookie
banner or a policy of your own beside them.

1. **The codes** in the environment, one variable per tool, listed in the README.
   Conversions keys are secrets and go where the project keeps its secrets.
2. **`analytics.New(analytics.FromEnv(os.Getenv))`** in `bootstrap/app.go`, once,
   with `PrivatePaths` for the product's own signed-in area. An error stops the
   boot.
3. **`tools.Headers()`** with the global middleware, and `tools.Close(ctx)` in the
   shutdown.
4. **`components.Consent(components.ConsentProps{Analytics: …, PolicyURL: …})`** at
   the end of every layout's body, and a button with
   `data-kyse-on-click="cookie-preferences"` in the footer.
5. **`tools.Track(w, r, analytics.Event{…})`** in the handler where it happened,
   before the answer is written.
6. **`components.Tools(components.ToolsProps{Analytics: …})`** in the privacy
   policy, in place of any list written by hand.

## Rules

- Never put an e-mail, a telephone, a CPF or a name in an event's `ID`, `Order` or
  `Item`. The event has no other field for text.
- A purchase is told when the payment is confirmed, with the product's own order
  number. From a webhook: `Visitor` at the checkout, `Report` at the confirmation.
- A parameter of the site's own that is safe to tell goes in `AllowedParameters`.
  Without it the advertising tags do not load on that address.
- The settings each company's panel needs are in `docs/destinations.md`. Automatic
  matching of e-mails and telephones stays off in every one of them.

## Symptoms

| what is seen | what is missing |
| --- | --- |
| no question on the site | no code is configured, or `components.Consent` is not in that layout |
| `Refused to load the script …` in the console | `tools.Headers()` is not in the chain, or something writes the policy outside it |
| the visit is counted and the pixel is silent | the address has a parameter that is not allowed: add it, or it is one no tool should see |
| nothing on the panel's pages | nothing runs there on purpose; the event waits for the next public page |
| a purchase counted twice | the `Order` is not the same on both sides, or the handler tells it on every view |
| everybody is asked again after a deploy | a tool was added or removed; the choice was about another list |
| every page view twice in Google Analytics | "Page changes based on browser history events" is on in the data stream |
