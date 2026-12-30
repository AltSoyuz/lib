# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.23.0]

### Added

- `backoffice`: `Purge` deletes, at the start then once a day, a session 30 days after its end, a code a day after it
  expires and a `signed_in` line of the audit log after a year. The last session of an account stays without its IP
  address nor its device, for "last seen". Nothing runs until the app calls it. Uses: maun, homeapp, Explore.
- `httpserver`: `LogPath`, the path of a request for a log line, without the secret of its link (the `{token}` of the route).

### Changed

- `httpserver`: `WriteError` logs `LogPath`, and `app_rate_limited_total` is labelled by the pattern of the route, as the
  request metrics are: the raw path put secret links in the log and made one series per link.

## [0.22.0]

### Added

- `errtrack`: with `-errors.dsn`, each error of the log is copied to an error tracker that speaks Sentry's protocol (Accroc,
  Sentry), with the stack of the call that logged it. A request refused as it should be (4xx) is not sent. The text of an
  error leaves the machine only when every package of the app it went through is in `Config.Shown`; people, email addresses
  and the values of a query never do. Moved from homeapp, second use in maun. New dependency: `sentry-go`, the official
  client, linked only in the apps that import `errtrack`.

## [0.21.2]

### Security

- `auth/passwords`: `NormalizeEmail` refuses an address over 254 bytes before it converts the domain (GO-2026-7051).
- `httpserver`: `IPRateLimiter` counts an IPv6 address as its /64, the least one customer gets. `ClientIP` still answers
  the whole address.
- `golang.org/x/net` v0.64.0, `x/text` v0.44.0 and `x/crypto` v0.60.0, for GO-2026-7051, GO-2026-5970 and GO-2026-5026.

## [0.21.1]

### Fixed

- Kit: the reload of v0.21.0 could lose a draft when only the page's query had changed since it was typed, and an action
  made by a swipe, which fires no click. The page's path is compared alone, and a pointer lifted counts as acting; a
  scroll does not.

## [0.21.0]

### Changed

- Kit: an app opened, or brought back from the background, on a version older than the server's reloads by itself once
  the worker holds the new files. Until now it only showed the banner, and a home screen app on iOS stays in memory for
  days: the old version stayed until a tap or another page. A page where the person tapped or typed, or with a sheet
  open, is left alone: the banner shows, and the next page loads the new version. At most one reload per minute.
  Tried in an app on the home screen of the iOS 26.5 simulator.

## [0.20.1]

### Fixed

- Kit: an app opened on a network slower than 4 s starts from the shell its worker kept, which can be the version before
  the last release, and nothing said so until it went to the background and back. It now asks for the server's version at
  each load too: the banner shows, and the next page loads the new version where the app reloads on `updated`.

## [0.20.0]

### Changed

- Kit: the design system. One look, tried in homeapp then validated on an iPhone, replaces the iOS purple one: Violet
  Bloom's colors, Plus Jakarta Sans on a wide screen (served by the kit), and from 1024px lists that stand on the page.
  `web/DESIGN.md` says which component for which need; `design/` shows them running and tests them in Chrome.
- **Breaking**, kit: `TabBar` is the phone's navigation only and takes no `brand`; the new `Sidebar` is the one of a wide
  screen, with groups. An app renders both in the shell's `floating`. Their
  names for a screen reader are `text.tabs` and `text.navigation`, where it was "Main", and the class `.tabbar` is gone:
  browser tests that look for them follow. A tab now opens where it was left, its query included: a page removes from its
  address a parameter that acts once (`?qr`).
- **Breaking**, kit: `sidebar.svelte.ts` is gone, its state is in `Sidebar.svelte`.
- Kit: the page is `#111113` in the dark and `#f3f2f8` in the light on a phone: an app puts them in its `app.html`
  (`theme-color`) and its manifest.

### Fixed

- Kit: white text on a `.filled.destructive` button reads in the dark (2.8 before) and on a phone, where it was red on
  violet; a touch screen at desktop width has its 44px controls in the light theme too; text reads on a pressed row of a
  sheet.

### Added

- Kit: `Bars`, `AddButton`, `Appearance` and `.tiles`, each drawn until now by two apps or more; `--brand-400`, `--green`,
  `--positive`, `--negative`, `--sidebar`. New words in `text.ts` to translate: `navigation`, `tabs`, `appearance`,
  `themes`, `details`, `highest`.
- Kit: `--page-width`, the column of a page: a composer fixed to the screen lines up on it. First use: Explore.
- Kit: a test holds the contrast of the text on each surface to WCAG AA.

## [0.19.1]

### Fixed

- `backoffice`: `app_page_open_days` and `app_page_opens` are computed at the first scrape of the day too, and the counts
  past a year deleted then: they waited for an open, so an app nobody opened any more kept the figures of its last day.
- Kit: `admin/Opens.svelte` calls its second list "Not opened in 30 days", which it is, instead of "Never opened", and
  says whose opens are counted under both: `counted`, for an app that counts fewer than its signed-in accounts.

## [0.19.0]

### Added

- `backoffice`: how much each page of an app is opened, to tell the pages in use from the ones nobody opens.
  `Config.Pages` lists the pages; `POST /api/v1/opens` counts one open, `GET /api/v1/admin/opens` reports 30 days, the
  admins and the other accounts apart; the metrics `app_page_open_days` and `app_page_opens` (`page`, `admin`) say the
  30 days before today and change once a day. None says which account opened a page, nor at what time. The counts are
  kept a year. An app without `Config.Pages` changes nothing; one that sets it copies the
  `page_counts` table of `schema.sql` into its migrations and compares the list with its routes in a test
  (`CheckPages`). First real uses: homeapp, maun, Soyspace. Where the others are one person, count the admins only.
- Kit: `opens.svelte.ts` sends the opens (`countOpens` in the root layout's script) and `admin/Opens.svelte` shows them.

## [0.18.0]

### Fixed

- `httpserver`: at the stop, `Serve` cancels the context of the requests still running after 8 of the 10 seconds it
  waits, so that it returns nil and the app ends normally (database closed, last log line written); it returned
  `context.DeadlineExceeded`, which the apps take for a fatal error. An API answer changes: `WriteError` answers a
  request canceled that way 503 `server_stopping`, whatever its status, and logs it as an error (`http request canceled by
  the server stop`). A handler must follow `r.Context()` to profit: one that detaches its long call
  (`context.WithoutCancel`, `context.Background`) still ends the stop in an error past 10 seconds, and one that returns
  without an answer when its context is done sends an empty 200.
- `claude`: `Stream` returns an error wrapping `io.ErrUnexpectedEOF` when the connection closes before `message_stop`; it
  returned nil, so an app took the half of an answer for the whole. The text received until then has gone to `onDelta`.
- `httpserver`: a method that is none of HTTP's own is labelled `other` in the request metrics: each invented word made
  series that were never freed. A request whose handler panics is counted, with status 500 (`http.ErrAbortHandler`
  excepted); it was not counted at all. The panic goes on to `net/http` as before.

## [0.17.1]

### Fixed

- Kit: `errorText` says `text.serverError` ("Something went wrong on the server. Try again.") for a 500, whose answer is
  only `internal` since 0.17.0: the screens showed that word. At the bump, an app in another language translates
  `serverError`, and one that reads the error code itself maps `internal` the same way.

## [0.17.0]

### Security

- `httpserver`: `DecodeJSON` refuses a body over 8 MB with an `*http.MaxBytesError`; it read any size into memory, on
  the public sign-in routes too. Its signature does not change, and a smaller limit set by the route
  (`http.MaxBytesReader`) still applies first. An API answer changes: such a body now gets the route's answer to an
  invalid one (400 in most). At the bump, check that no route takes a bigger JSON body through `DecodeJSON`; uploads
  read as multipart or as a raw body are not concerned.
- `httpserver`: an API answer changes: `WriteError` with a status of 500 always answers `{"error":"internal"}`. It sent
  the text of the error, which can hold a query, a table or a path of the server; the log line keeps it whole. Every
  other status, 502 and 503 included, still sends its text. At the bump, look for a screen that shows the server's
  error as is (it now shows `internal`), a test that reads the text of a 500, and an error code of the app's own sent
  with a 500: give that one another status.

### Changed

- `go.mod` asks for Go 1.27.5 (it was 1.26.1), whose standard library has the security fixes of 1.26.11 and 1.26.12, and
  CI reads its version there. At the bump, `go get` raises the app's own `go` line to 1.27.5: the image that builds the
  app must be `golang:1.27.5` or newer, since the official images do not download another toolchain by themselves
  (`GOTOOLCHAIN=local`) and an older one refuses to build.
- `backoffice`: the sign-in code routes allow one IP address 60 code requests and 240 verifies in 15 minutes, instead of
  5 and 20 a minute, so that a venue behind one address can sign in at once. Past it the answer is the same 429
  `rate_limit_exceeded`, but the wait is up to 15 minutes (`Retry-After: 900`) where it was one. The limits per email
  address (5 codes in 15 minutes, 100 wrong codes a day) do not change. The kit's `text.rateLimited` now says 15
  minutes: at the bump, change the app's own translation of it, and the docs and test comments that name 5 a minute.

### Fixed

- `backoffice`: a database error while reading or extending a session no longer signs the person out. An API answer
  changes: `Check`, `CheckAllowPending`, `RequireAdmin` and the routes behind them answer 500 and leave the cookie; they
  answered 401 and cleared it. An unknown, expired or revoked session still gets 401 and its cookie cleared. The log
  line is `http error` with status 500; `session_read_error` and `session_refresh_error` are gone. At the bump, check
  that the app keeps what it holds offline on a 500 from `/api/v1/me`, and drops it on a 401 only.

## [0.16.0]

### Added

- `backoffice`: `IssueCode`, `CheckCode` and `CloseCode` give an app codes of its own (proving an address, resetting
  a password) with the sign-in code's properties: 6 digits, HMAC under the process key, 15 minutes, one open code per
  address and purpose, 5 tries, and the same limit of 5 codes per address in 15 minutes, shared with the sign-in
  codes. `ErrInvalidCode`, `ErrTooManyAttempts`, `ErrTooManyCodes` and `ErrCodesLocked` are exported, their messages
  the API's error strings.

### Changed

- `backoffice`: an address gets at most 100 wrong codes in 24 hours, every code and purpose counted (NIST SP
  800-63B-4 3.2.2; a new code no longer starts the count over, 3.1.3.2). Past it, a code request and a verify answer
  429 `codes_locked`, until the wrong codes age past a day; nothing else changes. It reads `magic_links`, so an app
  must keep its code rows a day after they expire (Compass and Explore do). The kit's `SignIn` says it
  (`text.codesLocked`). Log `sign_in_codes_locked` (warn) and `codes_locked` for an app's code; `sign_in_wrong_code`
  gains `purpose`.
- `auth/passwords`: `CheckStrength` asks 15 characters (`MinLength`, NIST SP 800-63B-4 3.1.1.2 for a password that is
  the only factor), counted in code points; it asked 12 bytes. The limit of 72 bytes (`MaxBytes`, bcrypt's) stays.
  Existing passwords keep working: only a password being set is checked. An app showing the minimum must show 15.

## [0.15.0]

### Changed

- `httpserver`: the `path` label of `app_http_requests_total` and `app_http_request_duration_seconds` is now the route
  pattern the mux matched, without its method (`/api/files/{id}/thumb`), and `unmatched` for a request no pattern
  matched; it was the raw URL path, one never-freed series per distinct URL (ids, scanners' paths, 404s included).
  Metric names, other labels and `method` are unchanged. A dashboard or an alert filtering on a concrete path must
  filter on the pattern instead. The pattern is read from the request `Serve` hands to the handler: a middleware
  between `Serve` and the mux that passes a copy of the request (`http.MaxBytesHandler`, `r.WithContext`) hides it,
  and every request is then labelled `unmatched`.

## [0.14.0]

### Changed

- `web/` desktop look (from 1024px wide), redone: v0.13.0 gave it a Mac's classic metrics (small corners, 13px text,
  flat controls), a generation older than the phone's. Apple asks the same material and the same curves on every
  platform and a layout and a density of each (HIG, Liquid Glass; Designing for macOS), so the desktop is now the
  phone's look at a wide screen's size. A phone is untouched.
  - Corners and shapes are the phone's: `--radius-sm` 8px, `--radius` 14px, `--radius-lg` 26px, `--radius-xl` 34px
    (v0.13.0 set them to 5, 7, 10 and 12px), buttons and chips are capsules, the toolbar's buttons are round glass
    again, the search field is the phone's pill on the fill, a segmented control is a pill.
  - Type is the phone's iOS scale at a desk's size, bigger than v0.13.0's 13px: `--text-body` 15px (the phone's 17px),
    callout 14, subhead 13, footnote 12, caption 11, title3 18, title2 20, large title 28; `--leading` 1.35.
  - `--control-height` 36px (v0.13.0: 28px), a rows' padding is the phone's again.
  - Sidebar (`TabBar`): a floating panel of glass, 12px inside the window with the phone's corners, glass, edge and
    shadow tokens, rows and their selected highlight as capsules, above the sticky title bar. Its rail is 280px
    (256px wide, 12px of room on both sides); folded it is a small floating panel 48px wide that keeps the button
    (rail 72px).
  - The grouped colors, the fine `--separator` and the hover affordances of v0.13.0 stay.
  - An app that hard-codes the metrics of v0.13.0 (a 13px size, a 7px corner) looks a step off; one that reads the
    kit's tokens follows. Look at each app at 1440px at its next bump.

## [0.13.0]

### Added

- `web/TabBar.svelte`: from 1024px a button in the sidebar's header, and Cmd or Ctrl + `\`, fold the sidebar to a 48px
  strip that keeps the button, as the HIG asks of a sidebar (a show/hide button or command; not hidden by default). The
  choice is kept by the browser (`web/sidebar.svelte.ts`, `<html data-sidebar>`), the page takes the room, and the button
  is absent on a phone. New words in `web/text.ts`: `hideSidebar` and `showSidebar`; an app in another language adds
  them with `useText` at its bump (the English ones show until then).

### Changed

- `web/` desktop look (from 1024px wide), after SwiftUI on a Mac instead of shadcn/ui. A phone is untouched: everything
  is inside the `min-width: 1024px` query of `app.css` and of `TabBar.svelte`.
  - Colors: the phone's grouped palette (a gray window, white or gray cards, contrast already checked) replaces the
    flat white one. `--separator` is a fine rule at 11% of the foreground; `--input`, `--shadow-xs`, `--glass*`,
    `--chip` and `--bar` follow from the theme and are set for both themes.
  - Type: the "macOS built-in text styles" of Apple's Human Interface Guidelines (typography): `--text-large-title` 26px,
    title2 17px, title3 15px, body 13px, callout 12px, subhead 11px, footnote and caption 10px (the HIG's minimum),
    `--leading` 1.25 (the HIG's 16 on 13, 15 on 12, 14 on 11, 13 on 10).
  - Metrics, chosen here (the HIG gives no control height, row height or radius for a Mac): `--control-height` 28px,
    `--radius-sm` 5px, `--radius` 7px, `--radius-lg` 10px, `--radius-xl` 12px. A bordered button, a field and a search
    field sit on `--card`; a list row is 7px by 12px with its rule inset like its text.
  - Sidebar (`TabBar`): the selected row is a rounded highlight in the accent color (the HIG: persistently highlight
    the current selection), the icons take the accent color by default (HIG, Sidebars), rows a little taller, a 28px logo.
  - Toolbar (`TitleBar`): the back button and the trailing `.glass` buttons have no bezel, as a toolbar item on a Mac
    (HIG, Toolbars); they show a fill on hover.
  - An app that reads `--control-height`, `--radius*` or `--text-*` for its own boxes follows the new metrics; one that
    hard-codes them keeps its look. Look at each app at 1440px at its next bump: the layout of a page can change.

## [0.12.1]

### Fixed

- `web/Shell.svelte`: every navigation blurred the focused field, even one that stays on the page, so a search writing
  its query in the URL as one types lost its field at each pause. The field is now blurred only when the navigation
  leaves the page (`leavesPage` in `web/viewport.ts`), the case the blur exists for.

## [0.12.0]

### Added

- `web/app.css`: `.empty-title`, the title of an empty state above its `.empty-text` sentence, as Compass and Maun each
  drew it. Additive: an app's own scoped `.empty-title` still wins; it drops it at its next lib bump.

## [0.11.0]

### Added

- `web/app.css`: a bare `<input type="search">` is the search field, as Compass drew it: full width, a pill on
  `--fill` with a magnifier on a phone, a bordered field with the magnifier from 1024px. Migration: an app drops its own
  search component (Compass's `SearchField.svelte`) for the bare input, whose own styles would now fight the kit's.

## [0.10.0]

### Added

- `web/TitleBar.svelte`: `onmenu` makes the title a button with a chevron down, SwiftUI's title menu, for switching
  what the page belongs to (Explore's tours). Pages without it are unchanged.

## [0.9.0]

### Added

- `push`: Web Push notifications (RFC 8030, 8291, 8292), from Explore's `internal/push`, at their second use
  (homeapp). `New(Config{DB, Backoffice, Keys, Subject, Welcome})`, `Mount` for `GET /api/v1/push` and
  `PUT`/`DELETE /api/v1/push/subscription`, `Send` returning how many phones took the message, `NewKeys` and
  `ParseKeys` for the VAPID key; `schema.sql` is Explore's `push_subscriptions`. Explore keeps its own copy until it
  moves to this package.
- `web/push.ts`: the phone side, from Explore's `push.ts` and `notifications.ts`.

## [0.8.0]

### Added

- `backoffice`: the sign-in by a 6-digit code sent by email, which Explore and Compass each carried:
  `RequestCode` (`POST /api/v1/sign-in/code`) and `VerifyCode` (`POST /api/v1/sign-in/verify`), with the same
  limits (5 codes per address in 15 minutes, 5 wrong tries close a code, 5 requests and 20 verifications per
  minute and address) and the code logged as `login code (dev)` when the mailer is a blackhole. `SignIn` opens the
  session of an address the app proved another way (a password, a provider), with `also` for that call's own steps in its transaction; `Config.OnSignIn` runs the app's steps in every sign-in transaction, right after `Admit`. `HandleMe` (`GET /api/v1/me`) and
  `HandleSignOut` (`POST /api/v1/sign-out`). `Config.AppName` names the app in the email, `Config.CodeEmail`
  writes it in another language. `Me` carries `user_id` and `email`.
- `auth/schema/migrations/004_login_codes.sql`: the `attempts` column the code sign-in counts wrong tries in
  (Explore's 013 and Compass's 008 already have it).
- `web/SignIn.svelte`: the sign-in page of the code, from Explore's. `web/admin/Banners.svelte`: View as and the
  announcement for `TitleBar`'s `banners`, from the PageHeader of both apps.
- `web/text.ts`: the words of the kit outside `admin/`; `useText` puts an app in its own language.

### Removed

- `telegram` and `auth/magiclinks`: no app uses them any more.

## [0.7.0]

### Added

- `web/app.css`: a web look from 1024px wide, after shadcn/ui; below 1024px every page renders as before, pixel for
  pixel. Neutral surfaces (white or near black, a tinted sidebar), 1px edges, 8px controls 36px tall, 14px text on a
  16px root, 28px titles, Tabs-like `.segmented`, outline `.glass`, secondary `.tinted`, wrapping outline chips, text
  fields with a border and a soft focus ring. A touch screen at that width keeps 44px targets and 16px fields.
- `--card-edge`: the edge of a card, none on a phone and a 1px ring with a soft shadow on the web; `.list` and
  `.banner` carry it. An app's own card on `--card` adds `box-shadow: var(--card-edge)`, or it disappears on the
  white page of the web look in light mode.
- `--input` (web only): the border of a text field or an outline button.

### Changed

- `web/TabBar.svelte`: the sidebar is shadcn's: 256px, tinted, 32px rows with 16px icons, the current page on a muted
  fill with its icon in the tint, instead of a filled purple row.
- `web/TitleBar.svelte`: from 1024px, an inline title sits on the left after the back button, at a section title's
  size.
- `web/Sheet.svelte`: from 1024px, a dialog as tall as its content (512px wide at most), the title on the left,
  Cancel and Save or the close button on its right, a fade instead of the slide.

### Migration

- A text field outside a `.list` shows a border on the web: a field the app draws bare inside its own box (a search
  pill, a composer) sets `border: 0`, as the kit's fields in a list do.
- A button keeps its padding and weight; only `.filled`, `.tinted` and `.glass` change shape on the web.

## [0.6.0]

### Added

- `web/Tour.svelte` and `web/tour.ts`: the first-run tour of Compass, shared. A welcome (logo, rows of what the app does, a
  note), then one swiped page per step with the app's scene, a title, one sentence and Try it; dots, Skip, Continue and
  Get started. The app gives the content (`TourWelcome`, `TourStep`), a `scene` and an `icon` snippet, the page to
  start at, and keeps the page and where the tour leads (`onpage`, `ontry`, `onfinish`). Scenes draw on `.card`,
  `.label` and `.pill`, styled by the stage. `shownInTour(items, admin)` keeps what every account has: a step or a row
  of a feature kept to the admins stays out, for the admins too, and an `admin` step shows to the admins only.

## [0.5.0]

### Added

- `backoffice`: features an admin keeps to the admins, such as a beta. An app lists them in `Config.Features` (name
  and label); each is for everyone until an admin picks Admins in the back office. `Mount` serves
  `GET /api/v1/features` without a session, so an app used signed out hides them too, and
  `PUT /api/v1/admin/features/{name}`, audited as `audit.FeatureSet`. The audience is stored in a new `features`
  table (`backoffice/schema.sql`); an app that declares no feature never reads it and needs no migration.
- `web/features.svelte.ts`: `initFeatures(key)` in the root layout shows the features kept on the phone, offline
  included, then the server's; `featureOn(name, role)` says whether to show one, an admins feature only once /me gives
  the admin role. `web/admin/Features.svelte` is the back office's Features section, one Everyone or Admins picker
  per feature.

## [0.4.2]

### Changed

- `web/app.css`: chips are the filter chips of Apple's iOS 26 apps, measured on Shazam's library: 44px capsules 10px
  apart, body text, on `--chip` (a new token, lighter than the page in dark mode, white in light mode) instead of a
  34px fill. A chip of `.chip-row` is a button or a label, the latter over an invisible `<select>` for a menu.

## [0.4.1]

### Fixed

- `web/TitleBar.svelte`: the controls under a title (a search field, a segmented control) start 8px below the bar,
  19 points under the title's baseline as in Shazam. A 44px glass button of the bar touched the search field below
  it on an iPhone. A title bar without controls keeps its height.

## [0.4.0]

### Added

- `web/app.css`: `.glass`, a button on Liquid Glass for the controls of a bar, a sheet's header or a screen's
  overlay, and `.round`, an icon alone in a 44px circle. A `.filled` among the trailing controls of a title bar is
  as tall as they are, 44px.

### Changed

- `web/`: the look of Apple's iOS 26 apps, measured on Shazam. Large titles are heavy (800) and sit 4px higher.
  Section headers of grouped lists (`.section > h2`) are bold, 22px, in the text color and aligned with the list's
  edge, no longer gray uppercase footnotes inset like the cells: an app's headers show as written, so they are written
  in sentence case. Cards and lists round at 26px, the tab bar capsule is 62px tall. Content scrolls under a soft edge
  below the status bar and an inline title bar instead of a hairline. The back button of an inline title bar is
  `.glass.round`, its sides are as wide as their buttons (a wide Done no longer overflows onto the title, which stays
  centered while there is room), and the trailing controls of a title bar are 8px apart. A sheet's header buttons are
  44px capsules 12px from its corners: Cancel or Close `.glass`, Save `.filled`, the close button of a read only sheet
  `.glass.round`. A large title still starts at `--page-top`, below the blur iOS draws under the status bar of a home
  screen app, where a native app draws it about 24 points higher.

## [0.3.7]

### Fixed

- `web/Shell.svelte`: in an iPhone home screen app, a page left while its field still had the keyboard (a sheet's
  Save that navigates, a sign-in code) kept the viewport the keyboard had shortened, so the tab bar and the other
  fixed controls sat too high over an empty band. WebKit sends no focusout for a field that leaves with its page, the
  cue `pwa.svelte.ts` remeasures on; the shell now blurs the focused field in `beforeNavigate`, as a native app
  closes its keyboard. Tuned in compass (v0.7.35) and checked on an iPhone. The shell imports `$app/navigation`.

## [0.3.6]

### Fixed

- `web/TabBar.svelte`: on a phone, a long label (compass's Recordings among five tabs) crossed the round corners of
  the selected tab's pill. Labels are 10px, the size of an iOS tab bar's, and a tab is never narrower than its label
  plus the 8px the pill's corners take on each side at the label's baseline; the other tabs share the rest.

## [0.3.5]

### Security

- `auth/sessions.ReadCookie`: on HTTPS outside localhost, where `SetCookie` writes `__Host-session`, it reads only
  that cookie and no longer falls back to `sid`. A page on any sibling subdomain can set a `sid` cookie for the parent
  domain, and the fallback let it sign a signed-out visitor into the page owner's account. A `__Host-` cookie cannot
  be set from another host. Over plain HTTP and on localhost nothing changes.

## [0.3.4]

### Fixed

- `web/Sheet.svelte`, `web/app.css`: in light mode, an open sheet left a light band fading into its backdrop at the top
  of an iPhone home screen app. iOS tints the blur it draws under the status bar from the opaque strip at the top,
  never from the backdrop, so it kept the undimmed page's color. While a sheet is open, the status bar strip (and the
  top of an inline title bar) takes `--dimmed`, the page's color under the backdrop, and the backdrop starts below
  the strip. The sheet's `<dialog>` has the class `sheet`.

## [0.3.3]

### Fixed

- `httpserver.ServeSveltekitStaticFiles`: a missing file under `/_app/immutable/` answers 404 with
  `Cache-Control: no-store` instead of inheriting the year-long immutable cache of the hashed assets. A client that
  asked for a file of the previous build during a deploy kept that 404 for a year, a white screen on every launch.

## [0.3.2]

### Fixed

- `web/Sheet.svelte`: a sheet's top stays below the large title line (`--page-top` plus 16px) instead of 10px under
  the status bar, out of the blur iOS draws there in a home screen app.

## [0.3.1]

### Fixed

- `web/TitleBar.svelte`: an inline title bar starts at the height of a large title (`--page-top`), below the blur
  iOS draws under the status bar of a home screen app; it sat 16 points higher, in that blur.

## [0.3.0]

### Added

- `audit`: who changed what, in an app's `audit_events` table (`audit/schema.sql`): `Write` in the transaction of
  the change, `After` once it committed, `List` and `Since` for a back office, the account action codes.
- `backoffice`: the back office the apps share, on lib's auth tables plus `backoffice/schema.sql` (role, access
  state, pending_since, View as sessions, the announcement): `Check`/`CheckAllowPending`/`RequireAdmin` on every
  request (pending accounts get 403 `access_pending`, a View as is read only), `Admit` and `AuditSignIn` for an
  app's sign-in flows, `EndSession` for sign out, `MeOf` for `/me`, and `Mount` for `/api/v1/admin/*` (accounts,
  roles, restrict, approve, View as, announcement, audit log, account stats).
- `web/admin/`: the UI of the back office (accounts, announcement, audit log, stats, pending page, View as banner).

### Changed

- `web/TitleBar.svelte`: a gap between the last banner and the controls under the title.

## [0.2.0]

### Added

- `web/`: the UI kit shared by the SvelteKit apps (tokens and base CSS, `Shell`, `TabBar`, `TitleBar`,
  `Sheet`, PWA state, theme, API calls, service worker). Apps copy it into their `src/lib/kit/` from the lib
  version in their `go.mod`; see `web/README.md`.

### Changed

- `httpserver`: `ServeSveltekitStaticFiles` answers `/service-worker.js`, `/_app/version.json` and
  `*.webmanifest` with `Cache-Control: no-cache` (and the manifest content type), so an app always sees
  its new version. Apps that set these headers themselves can drop that code.

## [0.1.4]

### Changed

- `httpserver`: `WriteError` no longer logs a request its client canceled (a reload, a page left
  mid-load) as an error. It writes nothing, since nobody reads the answer, and logs an info line,
  `http request canceled by the client`, with the status, method, path and error. A request whose
  context ran out of time is still logged as an error.

## [0.1.3]

### Added

- `oauthgoogle`: working Google Sign-In implementation (authorization-code
  flow with PKCE, stdlib only): `Config`, `New`, `Configure`, `NewState`,
  `NewVerifier`, `ProviderName`; `Start` and `Callback` now perform the real
  redirect and token exchange with ID token claim validation.

### Changed

- `oauthgoogle`: `Start` now returns an `error` (previously no return value).

## [0.1.2]

### Added

- `auth/sessions`: `SessionPolicy`, `NewSessionPolicy`, `NextSessionExpiry` for session TTL and refresh logic.
- `auth/sessions`: `ParseAllowlistCSV` for parsing comma-separated email allowlists.
- `httpserver`: `WriteData` and `Heartbeat` helpers for Server-Sent Events.
- `provision` package added to module (VM provisioning model, templates, renderers, validation).

### Changed

- Replaced package README documentation with godoc-first package comments.
- Corrected package descriptions in repository and AI assistant documentation.

### Fixed

- `httpserver`: fixed data race in `TestHeartbeat` — body read now happens after goroutine stops.

## [0.1.0]

### Added

- Initial release.
- Packages: `auth` (passwords, sessions, magiclinks, schema), `buildinfo`,
  `claude`, `db`, `envflag`, `httpserver`, `logger`, `mailer`, `oauthgoogle`,
  `telegram`.
