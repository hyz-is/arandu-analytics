# Changelog

Everything worth knowing about a release of Arandu Analytics is recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
the versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

A published module version is immutable: Go serves it from the proxy forever, so
a release is corrected by another release and never by moving a tag.

## [Unreleased]

## [0.1.0] - 2026-12-30

### Added

- `New` and `FromEnv`: one code per tool, checked at boot. A tool without a code
  does not exist for the visitor, the policy or the privacy policy.
- `components.Consent`: the question by category, with refusing as easy as
  accepting, a way back through the `cookie-preferences` action, and a new
  question when the list of tools changes.
- `Headers`: the origins of the tools that are on, added to the
  Content-Security-Policy outside the private area. No `'unsafe-inline'` and no
  `'unsafe-eval'`.
- `Track`, `components.Event`, the `analytics-event` action and
  `arandu.analytics.track`: `sign_up`, `contact`, `purchase` and the application's
  own events, translated to each tool, with one ID for the browser and the server.
- `Visitor`, `Report`, `Deliveries` and `Deliver`: the conversions APIs, from the
  request, from a webhook or from the application's own queue.
- `components.Tools` and `Analytics.Tools`: what is on, for the privacy policy.
- Addresses without personal data, and no tool in the private area.
- Destinations:
  - Google Analytics 4, with Consent Mode.
  - Google Ads conversions, sharing the Google tag with Google Analytics.
  - The Meta pixel, with automatic collection turned off.
  - Meta's Conversions API, from the server, with no personal data and no IP address.
  - The TikTok pixel.
  - LinkedIn's Insight Tag and its conversions.
  - Microsoft Clarity.
  - Microsoft Advertising (UET).
  - Contentsquare, where new Hotjar accounts are made.
  - The pixel of ChatGPT Ads.
  - ChatGPT Ads' Conversions API, from the server.
