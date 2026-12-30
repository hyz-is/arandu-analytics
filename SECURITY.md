# Security policy

## Supported versions

The latest minor release of Arandu Analytics receives security fixes. Older minor
releases do not: a published Go module version is immutable, so a fix is a new
release rather than a moved tag.

## Reporting a vulnerability

Report it privately, through GitHub's advisory form:

<https://github.com/hyz-is/arandu-analytics/security/advisories/new>

or to <ajuda@hyz.is>. Do not open a public issue and do not describe the problem
in a pull request.

Include the version, the wiring, and the page or the request that triggers it.
Expect an acknowledgement within a few days.

## What is in scope

- a request to a third party, or a cookie of one, before the visitor accepted its
  category, or after they refused it;
- an e-mail, a telephone, a CPF, a name or the content of a form reaching a tool,
  in any form, hashed included;
- a tool running in the private area;
- a conversions key in a page, a log, an error or a `Delivery`;
- the policy gaining `'unsafe-inline'`, `'unsafe-eval'` or an origin of a tool that
  is not on.

## What is not

- What a company does with what it receives. Each one's privacy policy is linked
  in the list `components.Tools` prints.
- A setting in a tool's own panel that turns on what this package leaves off,
  such as automatic matching of e-mails. `docs/destinations.md` lists them.
