# Adding a tool

A tool is one Go file, one script when it runs in the browser, one scenario file
and one section of `docs/destinations.md`, in one commit. Nothing in the rest of
the package knows its name.

## Before the code

Read the company's own documentation and answer each of these with an address. A
question with no official answer keeps the tool out, or keeps that part out:

1. How is it loaded from a file, with no inline script? Does it need
   `'unsafe-inline'` or `'unsafe-eval'`? If it does, stop.
2. Which origins does it need, by directive?
3. Which cookies does it write, and for how long?
4. How is it told of consent, and how is it stopped? A tool that cannot be stopped
   is fine: the page is loaded again without it.
5. What does it call an account that was created, a contact and a purchase? What
   does it compare to count an event once?
6. What does it collect by itself? Form fields, e-mails, telephones? Which setting
   turns that off, in the code or in the company's panel? If none does, stop.
7. Does it read the address by itself, or can it be told one?

## The Go file

`<key>.go` has the format of the code and one `destination`:

- `tool`: the text the privacy policy prints, in Portuguese;
- `on`, `check`: whether the code is there, and whether it is well formed;
- `options`: what the script is given. Never a key;
- `policy`: the origins, by directive;
- `server`: only for a conversions API. `event` writes what the API reads, and
  answers nil when there is nothing to tell; `request` adds the key, and nothing
  else sees it.

Then one line in `destinations`, one field in `Config` and one variable in
`FromEnv`. A new tool changes the list, so every visitor is asked again.

## The script

`assets/destinations/<key>.js` calls `arandu.analytics.define(key, {…})`:

| | when it is called |
| --- | --- |
| `load(options, {choice, page})` | once, after the visitor accepted |
| `page(page, first)` | for each page, the first included |
| `event(event)` | `{name, id, amount, value, currency, order, item}` |
| `consent(choice)` | the choice may have changed and the tool is loaded |
| `stop()` | the visitor withdrew; the page is about to load again |
| `readsAddress: true` | the tag cannot be told a clean address |

It asks for the company's file with `arandu.analytics.script(src)`.

## The tests

`tests/Unit/testdata/destinations/<key>.js` runs the script against the stand-in
page, and `tests/Unit/<key>_test.go` checks the code, the origins and the list. A
conversions API is tested against a stand-in for its endpoint.
