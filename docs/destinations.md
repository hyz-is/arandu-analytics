# The tools

What each tool is told, what it writes, what it asks of the page, and where each
fact comes from. A fact with no official page is not used here, and is listed as
not published.

For every tool:

- it loads only after the visitor accepts its category;
- it is never told an e-mail, a telephone, a CPF, a name or the content of a form;
- what it is told by the page's own words is in
  `assets/destinations/<key>.js`, and by the server's in `<key>.go`.

The line *Address* says how the tool gets the address of the page. *Told*: the
package gives it the clean one. *Reads*: the tag reads it by itself, so it is not
loaded on a page whose address had to be cleaned.

The list of cookies is the company's own page and, beside it, what its script was
seen to write in a browser on 2026-12-30: `li_adsId`, `__oaiq_consent`,
`oaiq_consent`, `oaiq_cs:*` and TikTok's `tt_*` are in no page this package could
read, and they are in the list because a withdrawal has to delete them too.

## Google Analytics 4

| | |
| --- | --- |
| Category | measurement |
| Code | `GOOGLE_ANALYTICS_ID`: Google Analytics → Admin → Data streams → the site's stream → Measurement ID, `G-…` |
| Address | told (`page_location`, `page_referrer`) |
| Loads | `https://www.googletagmanager.com/gtag/js` |
| Consent | Consent Mode: everything denied, then `analytics_storage` granted. Google signals off |
| Stops | `ga-disable-<ID>` and the storage denied, then the page is loaded again |
| Counts once | a purchase, by `transaction_id` |

| event | told as |
| --- | --- |
| page view | `page_view` |
| `sign_up` | `sign_up` |
| `contact` | `generate_lead` |
| `purchase` | `purchase`, with `transaction_id`, `value`, `currency` and one item |
| other | the same name |

In the panel: Data streams → the stream → Enhanced measurement → Page views →
turn off "Page changes based on browser history events". The package already tells
each page, and with that setting on they are counted twice.

Sources:
[events](https://developers.google.com/analytics/devguides/collection/ga4/reference/events),
[page views](https://developers.google.com/analytics/devguides/collection/ga4/views),
[configuration](https://developers.google.com/analytics/devguides/collection/ga4/reference/config),
[consent](https://developers.google.com/tag-platform/security/guides/consent),
[turning it off](https://developers.google.com/tag-platform/security/guides/privacy),
[policy](https://developers.google.com/tag-platform/security/guides/csp),
[enhanced measurement](https://support.google.com/analytics/answer/9216061),
[cookies](https://support.google.com/analytics/answer/11397207).

## Google Ads

| | |
| --- | --- |
| Category | advertising |
| Code | `GOOGLE_ADS_ID` and one `GOOGLE_ADS_LABEL_…` per event: Google Ads → Goals → Conversions → the conversion action → Tag setup → Use Google Tag Manager shows the Conversion ID (write it as `AW-<ID>`) and the Conversion Label |
| Address | reads: no page says that a conversion's own address can be told |
| Loads | the Google tag, shared with Google Analytics |
| Consent | Consent Mode: `ad_storage`, `ad_user_data` and `ad_personalization` |
| Stops | the three denied, then the page is loaded again |
| Counts once | each conversion, by `transaction_id` |

`sign_up`, `contact`, `purchase` and the application's own events are each a
`conversion` of the label they were given. One without a label is not told. A page
view is not told: the tag records the click and nothing else.

Enhanced conversions, which send a hashed e-mail or telephone, stay off in the
conversion action's settings.

Sources:
[conversions](https://developers.google.com/tag-platform/devguides/conversions),
[transaction ID](https://support.google.com/google-ads/answer/6386790),
[consent](https://developers.google.com/tag-platform/security/guides/consent),
[policy](https://developers.google.com/tag-platform/security/guides/csp),
[cookies](https://business.safety.google/adscookies/).

## Pixel da Meta

| | |
| --- | --- |
| Category | advertising |
| Code | `META_PIXEL_ID`: Meta Events Manager → Data sources → the pixel → its ID |
| Address | reads |
| Loads | `https://connect.facebook.net/en_US/fbevents.js` |
| Collects by itself | nothing: `autoConfig` is off before `init`, so clicks on buttons and the page's metadata are not sent, and `disablePushState` leaves each page to the package |
| Stops | `fbq('consent', 'revoke')`, then the page is loaded again |
| Counts once | each event, by its name and `eventID`, within 48 hours |

| event | told as |
| --- | --- |
| page view | `PageView` |
| `sign_up` | `CompleteRegistration` |
| `contact` | `Contact` |
| `purchase` | `Purchase`, with `value` and `currency` |
| other | `trackCustom` with the same name |

In the panel: Events Manager → the pixel → Settings → Automatic advanced matching
stays **off**. It reads e-mails and telephones from the page's forms, and only the
panel can turn it on or off.

The 90 days of `_fbc` are in Meta's documentation. Those of `_fbp`, and the
`multiFbc` entry of the browser's storage, are read in Meta's own script, which
gives all three the same constant.

Sources:
[reference](https://developers.facebook.com/docs/meta-pixel/reference),
[automatic configuration and policy](https://developers.facebook.com/docs/meta-pixel/advanced),
[consent](https://developers.facebook.com/docs/meta-pixel/implementation/gdpr),
[navigation without a load](https://developers.facebook.com/docs/meta-pixel/implementation/tag_spa),
[one event from two sides](https://developers.facebook.com/docs/marketing-api/conversions-api/deduplicate-pixel-and-server-events),
[cookies](https://developers.facebook.com/docs/marketing-api/conversions-api/parameters/fbp-and-fbc).

## API de Conversões da Meta

| | |
| --- | --- |
| Category | advertising |
| Code | `META_CONVERSIONS_TOKEN`, a **secret**: Meta Events Manager → the pixel → Settings → Conversions API → Generate access token. It needs `META_PIXEL_ID` and `APP_URL` |
| Runs | on the server: `POST https://graph.facebook.com/v27.0/<pixel>/events` |
| Consent | only for a visitor who accepted advertising, read from the cookie of the request |
| Counts once | with the pixel, by the event's name and `event_id` |
| Retries | in the background: 2 s, 10 s, 1 min and 5 min after an answer that may change. A refusal is final |

What is sent, and it is all of it: `event_name`, `event_time`, `event_id`,
`event_source_url` (cleaned), `action_source`, `client_user_agent`, `_fbp`, `_fbc`,
and `value` with `currency`.

Meta requires the browser's name for an event of a website and refuses an event that
has nothing else to match by, so one with neither `_fbp` nor `_fbc` is not sent. The IP
address is optional, and is not sent. Neither is an e-mail, a telephone, a name or a
CPF, hashed or not.

The token goes in the body and not in the address. An error of Meta's is written down
by its codes alone, because its message for a wrong token repeats the token.

Sources:
[using the API](https://developers.facebook.com/docs/marketing-api/conversions-api/using-the-api),
[the event](https://developers.facebook.com/docs/marketing-api/conversions-api/parameters/server-event),
[the visitor](https://developers.facebook.com/docs/marketing-api/conversions-api/parameters/customer-information-parameters),
[good practice](https://developers.facebook.com/docs/marketing-api/conversions-api/best-practices),
[one event from two sides](https://developers.facebook.com/docs/marketing-api/conversions-api/deduplicate-pixel-and-server-events),
[versions](https://developers.facebook.com/docs/graph-api/changelog).

## Pixel do TikTok

| | |
| --- | --- |
| Category | advertising |
| Code | `TIKTOK_PIXEL_ID`: TikTok Ads Manager → Events Manager → Connect data source → Web → the pixel → its ID |
| Address | reads |
| Loads | `https://analytics.tiktok.com/i18n/pixel/events.js` |
| Collects by itself | `historyObserver` is off, so each page is told once, by the package |
| Stops | `ttq.revokeConsent()`, then the page is loaded again |
| Counts once | each event, by its name and `event_id` |

| event | told as |
| --- | --- |
| page view | `page` |
| `sign_up` | `CompleteRegistration` |
| `contact` | `Contact` |
| `purchase` | `Purchase`, with `value` and `currency` |
| other | not told: TikTok's page lists the events it takes, and no other |

`bytedance:` and `sslocal:` in `frame-src` are in TikTok's own list. They are how the
pixel talks to TikTok's app when the page is open inside it, which is where a visit
from an advertisement starts.

In the panel: Events Manager → the pixel → Settings → Automatic advanced matching
stays **off**. It reads e-mails and telephones from the page's forms.

TikTok says it keeps data in Singapore, Malaysia, Thailand, the United States and the
European Economic Area.

Sources:
[installing](https://business-api.tiktok.com/portal/docs?id=1739585702922241),
[events](https://business-api.tiktok.com/portal/docs?id=1739585696931842),
[consent](https://business-api.tiktok.com/portal/docs?id=1795929012554754),
[navigation without a load](https://business-api.tiktok.com/portal/docs?id=1801524003169281),
[one event from two sides](https://business-api.tiktok.com/portal/docs?id=1739584864945154),
[policy](https://business-api.tiktok.com/portal/docs?id=1739585704427522),
[cookies](https://ads.tiktok.com/help/article/using-cookies-with-tiktok-pixel),
[where data is kept](https://www.tiktok.com/legal/page/row/privacy-policy/pt-BR).

## LinkedIn Insight Tag

| | |
| --- | --- |
| Category | advertising |
| Code | `LINKEDIN_PARTNER_ID`: Campaign Manager → Measure → Signals manager → Insight Tag → "I will use a tag manager". One `LINKEDIN_CONVERSION_…` per event: Measure → Conversion tracking → the conversion, installed by event → its `conversion_id` |
| Address | reads |
| Loads | `https://snap.licdn.com/li.lms-analytics/insight.min.js` |
| Collects by itself | the address, the referrer, and the clicks on buttons (Website Actions) |
| Stops | no page documents a way: its cookies are deleted and the page is loaded again without it |
| Counts once | each conversion, by `event_id` |

`sign_up`, `contact`, `purchase` and the application's own events are each the
conversion they were given. One without a conversion is not told. The value of a
purchase is **not** told: the tag's script reads one, and no page this package could
read documents it. Set the value in the conversion's settings.

In the panel: enhanced matching and enhanced conversion tracking stay **off**. They
send e-mails, hashed.

LinkedIn also names `p.adsymptotic.com` and domains of an older tag in its list. The
script does not ask for them, and they are not in the policy.

Sources:
[partner ID](https://www.linkedin.com/help/lms/answer/a415871),
[official template](https://github.com/linkedin/linkedin-gtm-community-template),
[one event from two sides](https://learn.microsoft.com/en-us/linkedin/marketing/conversions/deduplication),
[domains](https://www.linkedin.com/help/lms/answer/a425696),
[what it collects](https://www.linkedin.com/help/lms/answer/a427660),
[enhanced conversion tracking](https://www.linkedin.com/help/lms/answer/a423304),
[Website Actions](https://www.linkedin.com/help/lms/answer/a1377941),
[cookies](https://www.linkedin.com/legal/l/cookie-table).

## Microsoft Clarity

| | |
| --- | --- |
| Category | measurement. `ad_Storage` is always denied |
| Code | `CLARITY_PROJECT_ID`: Clarity → the project → Settings → Setup |
| Address | reads |
| Loads | `https://www.clarity.ms/tag/<ID>` |
| Collects by itself | clicks, scrolling, movement and the page's content. What is typed in a field is always masked |
| Consent | `consentv2`, before the tag starts |
| Stops | `consentv2` denied and `consent` false, which erases its cookies, then the page is loaded again |

An event is told by its name, with no value. A navigation without a load is followed
by the tag itself, as its published source shows.

In the panel: Settings → Setup → cookies off by default, so nothing is stored until
the package says the visitor accepted; Settings → Masking → Strict, or Balanced with
`data-clarity-mask="true"` on what shows a person. Clarity is not for a site aimed at
people under 18.

Microsoft's page gives the names of the cookies and not how long they last, except
for `MUID`, whose 13 months are in the page about Microsoft Ads. The list says so.
Recordings are kept for 30 days and heat maps for 9 months. The country where they are
kept is not published.

The example of a policy in Microsoft's page has `'unsafe-inline'`, for the snippet it
asks to paste. The package loads the tag from its own file and does not need it.

Sources:
[API](https://learn.microsoft.com/en-us/clarity/setup-and-installation/clarity-api),
[consent](https://learn.microsoft.com/en-us/clarity/setup-and-installation/clarity-consent-api-v2),
[policy](https://learn.microsoft.com/en-us/clarity/setup-and-installation/clarity-csp),
[cookies](https://learn.microsoft.com/en-us/clarity/setup-and-installation/clarity-cookies),
[masking](https://learn.microsoft.com/en-us/clarity/setup-and-installation/clarity-masking),
[how long data is kept](https://learn.microsoft.com/en-us/clarity/setup-and-installation/data-retention),
[questions](https://learn.microsoft.com/en-us/clarity/faq),
[navigation in the source](https://github.com/microsoft/clarity/blob/master/packages/clarity-js/src/core/history.ts).

## Microsoft Ads (UET)

| | |
| --- | --- |
| Category | advertising |
| Code | `MICROSOFT_UET_ID`: Microsoft Advertising → Conversions → UET tags → View tag → the `ti` number |
| Address | reads |
| Loads | `https://bat.bing.com/bat.js` |
| Consent | `ad_storage` denied, then granted, before the tag starts |
| Stops | `ad_storage` denied, its cookies are deleted and the page is loaded again |
| Counts once | no page says so: a purchase carries `transaction_id`, and the package tells each event once in a browser |

| Event | Told as |
| --- | --- |
| the first page | `pageLoad` |
| each later page | `page_view` with `page_path` |
| `sign_up` | `sign_up` |
| `contact` | `generate_lead` |
| `purchase` | `purchase` with `revenue_value`, `currency` and `transaction_id` |
| the application's own | its name |

An event only counts as a conversion after a goal is made for it: Conversions →
Conversion goals → Event, with the action named as in the table.

In the panel: enhanced conversions and the link between UET and Clarity stay **off**.
The first sends e-mails and telephones, hashed.

Microsoft's page about the policy lists `script-src` and `img-src`. `connect-src` is
what the official script asks for. The duration of `MR` and `MSPTC` is not published.
The data is kept for 390 days.

Sources:
[consent](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uet_consent),
[policy](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uetv2csp),
[cookies and questions](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uet_faq),
[parameters](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uet_parameters_table),
[value](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uetv2revenuevariables),
[events](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uetv2customevent),
[examples](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_proc_uet_exampleeventsecommerce),
[safeguards](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uettechnicalsafeguards),
[where the tag is](https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_proc_uetv2findtag).

## Contentsquare (Hotjar)

Hotjar makes no new accounts: "It's no longer possible to create a new account on
Hotjar". A new one is made at Contentsquare, which has the recordings and the heat
maps, and this is its tag.

| | |
| --- | --- |
| Category | measurement |
| Code | `CONTENTSQUARE_TAG_ID`: the name of the file in the installation code, `https://t.contentsquare.net/uxa/<ID>.js` |
| Address | is told: the path and the parameters are the clean ones |
| Loads | `https://t.contentsquare.net/uxa/<ID>.js` |
| Collects by itself | clicks, scrolling, movement and the page's content |
| Stops | `optout`, its cookies are deleted and the page is loaded again |

| Event | Told as |
| --- | --- |
| the first page | the tag's own, with `setPath` and `setQuery` |
| each later page | `trackPageview` |
| `purchase` | `trackPageEvent` and a transaction with its number, value and currency |
| the others | `trackPageEvent` with the name |

In the panel: Data masking stays on Full or Partial masking.

Contentsquare's base policy also has `'unsafe-inline'` in the scripts, for the
snippet it asks to paste, and `app.contentsquare.com`, for opening the site inside its
panel to draw a zoning. The package needs the first for nothing. Without the second,
the zoning opened from the panel does not work on the site; recordings and heat maps
do not depend on it. The surveys need `'unsafe-inline'` in the styles and are not
supported.

The pages this package could read do not say in which country the data is kept. The
list says so. The contract with Contentsquare is where it is written.

Sources:
[no new Hotjar accounts](https://contentsquare.com/hotjar/),
[policy](https://docs.contentsquare.com/en/web/content-security-policy/),
[commands](https://docs.contentsquare.com/en/web/command-reference/),
[pages](https://docs.contentsquare.com/en/web/sending-pageviews/),
[refusal](https://docs.contentsquare.com/en/web/send-the-users-decisions-about-data-collection/),
[cookies](https://docs.contentsquare.com/en/web/cookies/),
[personal data](https://docs.contentsquare.com/en/web/personal-data-handling/).

## ChatGPT Ads

| | |
| --- | --- |
| Category | advertising |
| Code | `OPENAI_ADS_PIXEL_ID`: Ads Manager of OpenAI → Conversions → the Pixel ID |
| Address | the pixel sends the site's origin alone |
| Loads | `https://bzrcdn.openai.com/sdk/oaiq.min.js` |
| Consent | denied, then granted, before the pixel starts |
| Stops | `consent` false, which removes its cookies, then the page is loaded again |
| Counts once | with the server's event, by the event's ID |

| Event | Told as |
| --- | --- |
| each page | `page_viewed` |
| `sign_up` | `registration_completed` |
| `contact` | `lead_created` |
| `purchase` | `order_created` with the value in cents |
| the application's own | `custom` with its name |

An event of the application must not have one of OpenAI's own names, such as
`order_created`: it is refused.

In the panel: automatic advanced matching stays **off**. It looks for e-mails and
telephones in the page. OpenAI publishes no format for the pixel ID, so the check is
only for characters that cannot be in one.

Sources:
[pixel](https://developers.openai.com/ads/measurement-pixel),
[events](https://developers.openai.com/ads/supported-events),
[pixel and server together](https://developers.openai.com/ads/conversion-tracking).

## API de Conversões do ChatGPT Ads

| | |
| --- | --- |
| Category | advertising |
| Code | `OPENAI_ADS_CONVERSIONS_KEY`: Ads Manager of OpenAI → Conversions → the Conversions API key. It needs the pixel ID |
| Sends to | `https://bzr.openai.com/v1/events`, from the server |
| Sends | the event, its ID and time, the public page, the click (`__oppref`) and the value in cents |
| Never sends | e-mail, telephone, CPF, name, IP address, the browser's name, the browser reference (`__obref`) |
| Counts once | with the pixel's event, by the same ID |

A visitor no advertisement brought has no `__oppref`, and nothing is sent for them.
OpenAI takes an event up to 7 days after it happened.

Sources:
[Conversions API](https://developers.openai.com/ads/conversions-api),
[the click](https://developers.openai.com/ads/conversions-api/preserve-click-ids).

## Left out

**Kwai.** Its pixel is not in this package. The
[official document](https://docs.qingque.cn/d/home/eZQCNZ1wBFnEpQEAMmOhfoVwI), in
Chinese, gives no command for consent, no list of origins for a policy and no list of
cookies. The official script (`s1.kwai.net`) also looks for e-mails and telephones in
the forms, in the page and in `dataLayer`, and sends them hashed, with no documented
way to turn that off. Questions 2, 3, 4 and 6 of
[adding a tool](adding-a-destination.md) have no answer. It comes in when Kwai
documents them.

**The older Hotjar tag** (`static.hotjar.com`). New accounts are not made there, and
its help centre refuses automated reading, so its origins and cookies could not be
checked. A site that has an old account can move it to Contentsquare.

**Matching by person** (enhanced conversions, advanced matching, `setUserData`,
`identify`). Every company here offers it, and none is used: it is the visitor's
e-mail or telephone, hashed. If the setting is turned on in a company's panel, the
company's own script may collect it, so each section says which one stays off.
