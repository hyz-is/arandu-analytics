# Working on Arandu Analytics

This is an Arandu package that runs measurement and advertising tools behind the
visitor's choice: the question and the list of tools in `components/`, the page's
script in `assets/`, the Content-Security-Policy, and the conversions APIs called
from the server. It is a Go module somebody `go get`s and imports.

It began as the package skeleton and the HTTP module the template ships was
removed on purpose: there is no entity, no table, no policy, no route and nothing
to register. Nothing here should grow back into a module.

Read `.agents/skills/` before writing code, and `docs/adding-a-destination.md`
before adding a tool.

## The gates

Nothing is finished until all five exit zero.

```sh
export GOWORK=off
aru view:build
gofmt -l $(find . -name '*.go' -not -path '*/testdata/*' -not -name '*.kyse.go')
go build ./...
go vet ./...
go test -race ./...
```

`aru view:build` compiles each `components/*.kyse.go` into the file beside it.
The compiled files are committed, because `go get` has no build step.

`GOWORK=off` is not a preference: this checkout may sit beside a Go workspace that
does not list it. `aru doctor` is not a gate; it reads applications, and
`tests/Unit/audit_test.go` is what compares `arandu.mod.toml` with the code.

## Where things are

| file | what it decides |
| --- | --- |
| `config.go` | the codes and the site's rules, and what stops the boot |
| `destination.go` | what a tool is, and the list of every one |
| one file per tool | its code, its text for the privacy policy, its origins, its server side |
| `assets/analytics.js` | whether a tool runs: the choice, the private area, the address, the events |
| `assets/destinations/*.js` | how each tool is loaded and told, and nothing else |
| `address.go` | the address rules, the same as the script's: `testdata/addresses.json` runs against both |
| `headers.go` | the origins added to the policy |
| `event.go`, `delivery.go` | the event, the cookie the browser reads, the conversions APIs |
| `docs/destinations.md` | every fact about a tool, with its official source |

## The five properties

A change that breaks one of them is not merged, whatever else it improves.

1. **Nothing before the choice.** No request to a third party and no cookie, not
   even one that stores nothing, until the visitor accepted that category.
2. **No personal data, hashed or not.** `Event` has no field that could carry it
   and gets none. A tool whose tag collects it by itself stays out.
3. **The policy is never loosened.** A tool that needs `'unsafe-inline'` or
   `'unsafe-eval'` stays out, and `docs/destinations.md` says why.
4. **Only what the company documents.** A command, a cookie or a duration that is
   in no official page is not used, and is written down as not published.
5. **A key stays on the server.** It is a `Secret`, it is in one request, and it is
   in no log, error, `Delivery` or page.

`arandu.mod.toml` declares `network = true` for the conversions APIs alone.
`init` calls `view.RegisterAsset` and nothing else, and `TestThePackageIsALibrary`
holds it, together with the list of imports: the standard library, `hesape/http`,
`hesape/view`, `kyse/components` and `kyse/icons`.

## Writing code

Everything in the source is in English. What a visitor reads is in Portuguese.
Every exported symbol carries a doc comment that documents the symbol and nothing
else: no date, no issue number, no other repository.

Tests go under `tests/Unit`, declaring `package unit_test`, and see what a caller
sees. No test calls a platform.
