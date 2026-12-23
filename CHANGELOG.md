# Changelog

## [0.8.0]

A message, group, form and event toolkit, a policy signer, and a relay with groups, media, moderation, metrics and a dashboard. Relay operators: back up the store and read the breaking changes below before upgrading.

### Added

#### Commands

- Adds `ncli event`: `verify`, `get`, `show`, `thread`, `diff`, `seen` and `rebroadcast` work on any event, and `new`, `id`, `validate`, `encode`, `wrap`, `unwrap`, `react`, `reply`, `post`, `repost` and `delete` build and send your own. ([#144](https://github.com/ohstr/ncli/pull/144), [#199](https://github.com/ohstr/ncli/pull/199))
- Adds `ncli dm`: `send`, `read`, `react` and `unreact` for NIP-17 private messages, plus `prove` and `verify` to show a third party one message without a key that opens any other. `read` opens only messages from `--from` senders. ([#199](https://github.com/ohstr/ncli/pull/199), [#209](https://github.com/ohstr/ncli/pull/209))
- Adds `ncli groups` for NIP-29 groups and subgroups: create, edit, join, invite, manage members and pins, and `send`, `read` or `feed` messages. ([#94](https://github.com/ohstr/ncli/pull/94), [#103](https://github.com/ohstr/ncli/pull/103), [#104](https://github.com/ohstr/ncli/pull/104), [#108](https://github.com/ohstr/ncli/pull/108), [#199](https://github.com/ohstr/ncli/pull/199))
- Adds `ncli form` for NIP-PF forms: questions with recommended options, sent privately, to a group or publicly, then answered and closed with a result. ([#218](https://github.com/ohstr/ncli/pull/218), [#227](https://github.com/ohstr/ncli/pull/227))
- Adds `ncli space` for NIP-53 meeting spaces, with chat and a live roster in `space join`, and `ncli huddle list` for a relay's live rooms. Hearing the call needs a build with `-tags huddleaudio`. ([#66](https://github.com/ohstr/ncli/pull/66), [#76](https://github.com/ohstr/ncli/pull/76), [#87](https://github.com/ohstr/ncli/pull/87), [#93](https://github.com/ohstr/ncli/pull/93), [#119](https://github.com/ohstr/ncli/pull/119))
- Adds `ncli signer serve`, a local signer on a unix socket that signs only what its policy allows, with `signer check` and `signer status`. ([#128](https://github.com/ohstr/ncli/pull/128), [#199](https://github.com/ohstr/ncli/pull/199), [#208](https://github.com/ohstr/ncli/pull/208), [#212](https://github.com/ohstr/ncli/pull/212))
- Adds `--signer` to `id sign`, `publish`, `nip98` and the `event`, `dm`, `groups` and `form` commands that sign, so the key can stay in `ncli signer serve` or a NIP-46 bunker. ([#128](https://github.com/ohstr/ncli/pull/128), [#139](https://github.com/ohstr/ncli/pull/139), [#199](https://github.com/ohstr/ncli/pull/199), [#211](https://github.com/ohstr/ncli/pull/211), [#218](https://github.com/ohstr/ncli/pull/218))
- Adds NIP-42 login to relays that require it: `--auth-identity` on `find` and `dump`, `--auth-signer` on `publish` and `apply`. A refused login exits 7 with a `reason`. ([#100](https://github.com/ohstr/ncli/pull/100), [#139](https://github.com/ohstr/ncli/pull/139))
- Adds `find --follow`, which prints each new event as a JSON line and reconnects; `--state` resumes after a restart without gaps or repeats. ([#199](https://github.com/ohstr/ncli/pull/199), [#216](https://github.com/ohstr/ncli/pull/216))
- Adds `profile set`, `profile relays set`, `profile follow`/`unfollow` and `profile mute`/`unmute`, which change only what you name in your current version. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `ncli id import`, `id relabel` and `id rm` for vault identities. ([#124](https://github.com/ohstr/ncli/pull/124))
- Adds NIP-OA owner attestations: `id attest` signs one, `--auth` attaches it to events, and `dm`, `groups` and `form` output shows who attested a sender (`--trust-owners`). ([#208](https://github.com/ohstr/ncli/pull/208), [#218](https://github.com/ohstr/ncli/pull/218), [#219](https://github.com/ohstr/ncli/pull/219))
- Adds `ncli nip98 <url> <method>`, which prints a signed NIP-98 `Authorization` header. ([#211](https://github.com/ohstr/ncli/pull/211))
- Adds `ncli skills list|show|install`, the agent skills that match your ncli version; `install` needs `--dir`. ([#126](https://github.com/ohstr/ncli/pull/126), [#141](https://github.com/ohstr/ncli/pull/141))
- Adds background use of `ncli bunker` without a terminal, with `bunker pending list|approve|reject` and `bunker sessions set-grant`. ([#119](https://github.com/ohstr/ncli/pull/119))
- Accepts an npub, nprofile, NIP-05 address or vault label wherever a person is named, such as `--authors`, `--tag p=` and `relay members`. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `-e -` to `id sign` and `publish` and `-o -` to `id sign` for use in pipes, and `-S` as short for `--since`. ([#144](https://github.com/ohstr/ncli/pull/144), [#199](https://github.com/ohstr/ncli/pull/199))

#### Relay

- Adds NIP-29 group hosting, with roles, extra admins, a moderation log, pending joins and seat notices set under `groups:`. ([#96](https://github.com/ohstr/ncli/pull/96), [#145](https://github.com/ohstr/ncli/pull/145), [#148](https://github.com/ohstr/ncli/pull/148), [#224](https://github.com/ohstr/ncli/pull/224), [#243](https://github.com/ohstr/ncli/pull/243))
- Adds NIP-86 management (`nip86:`): ban pubkeys and events, allow or disallow kinds, block IPs, edit the relay's name, description and icon, and manage members and roles. `nip86.admins` lets keys other than the relay's own do it. ([#85](https://github.com/ohstr/ncli/pull/85), [#146](https://github.com/ohstr/ncli/pull/146))
- Adds member roles that carry tasks (`membership.roles`), such as inviting, banning, uploading or creating groups. ([#243](https://github.com/ohstr/ncli/pull/243))
- Adds `relay invites get`, `relay invites create --expires-at` and `--no-expiry`, bounded by `membership.inviteMaxTTL` (30 days by default) and `inviteAllowNoExpiry`. ([#221](https://github.com/ohstr/ncli/pull/221))
- Adds rate limits per pubkey and per IP (`limits:`), off until set; a public relay without them logs a warning. Behind a reverse proxy, list it in `limits.trustedProxies` or all clients share one limit. ([#241](https://github.com/ohstr/ncli/pull/241), [#245](https://github.com/ohstr/ncli/pull/245), [#251](https://github.com/ohstr/ncli/pull/251))
- Adds an admin listener (`admin:`, `127.0.0.1:<port+1>` by default) for `relay status`, `relay index`, `relay jobs` and Prometheus metrics behind `relay metrics token add`. It refuses to start off loopback without TLS. ([#154](https://github.com/ohstr/ncli/pull/154), [#155](https://github.com/ohstr/ncli/pull/155), [#158](https://github.com/ohstr/ncli/pull/158))
- Adds a web dashboard with live charts and index jobs, served by the relay (`admin.dashboard.enabled`) or locally by `ncli relay dashboard`. Sign in with a NIP-07 extension, a secret key or a NIP-46 signer, as the relay's key or one listed in `admin.pubkeys`. ([#156](https://github.com/ohstr/ncli/pull/156), [#160](https://github.com/ohstr/ncli/pull/160), [#162](https://github.com/ohstr/ncli/pull/162), [#178](https://github.com/ohstr/ncli/pull/178), [#181](https://github.com/ohstr/ncli/pull/181))
- Adds an HTTP bridge (`httpBridge:`) for one-shot requests signed with NIP-98: `POST /query`, `/events` and `/count`. ([#90](https://github.com/ohstr/ncli/pull/90), [#91](https://github.com/ohstr/ncli/pull/91), [#224](https://github.com/ohstr/ncli/pull/224))
- Adds Blossom media storage on the relay's own origin (`blossom:`), in a directory or any S3-compatible store. ([#224](https://github.com/ohstr/ncli/pull/224), [#243](https://github.com/ohstr/ncli/pull/243), [#244](https://github.com/ohstr/ncli/pull/244), [#246](https://github.com/ohstr/ncli/pull/246))
- Adds voice, video and screen-share rooms (`huddle:`), over WebSocket for audio and WebRTC for browsers. ([#66](https://github.com/ohstr/ncli/pull/66), [#82](https://github.com/ohstr/ncli/pull/82), [#151](https://github.com/ohstr/ncli/pull/151), [#253](https://github.com/ohstr/ncli/pull/253))
- Adds NIP-85 profile stats (`cache.profiles.stats`), the relay's own NIP-66 stats (`cache.relay.stats`) and presence (`presence:`). ([#184](https://github.com/ohstr/ncli/pull/184), [#187](https://github.com/ohstr/ncli/pull/187), [#224](https://github.com/ohstr/ncli/pull/224))
- Adds `relay verify <who>`, which shows a profile's stored NIP-05 and lightning checks, score and stats; `--refresh` checks again now. ([#184](https://github.com/ohstr/ncli/pull/184))
- Adds `relay --check`, which validates a config without starting and fails on unknown keys; a normal start only warns about them. ([#185](https://github.com/ohstr/ncli/pull/185), [#236](https://github.com/ohstr/ncli/pull/236))
- Adds a homepage for browsers at the relay's URL, built from its NIP-11, with `nip11.icon` and `nip11.banner`; `homepage: false` turns it off. ([#160](https://github.com/ohstr/ncli/pull/160), [#165](https://github.com/ohstr/ncli/pull/165), [#166](https://github.com/ohstr/ncli/pull/166))
- Adds `listen` to bind one address instead of every interface, `logs.level`, `logs.file` and `pprofAddr`. ([#131](https://github.com/ohstr/ncli/pull/131), [#168](https://github.com/ohstr/ncli/pull/168), [#237](https://github.com/ohstr/ncli/pull/237))
- Adds a Helm chart and ready-to-run Compose stacks for personal, public-search and community relays under `deploy/`. ([#224](https://github.com/ohstr/ncli/pull/224), [#235](https://github.com/ohstr/ncli/pull/235), [#249](https://github.com/ohstr/ncli/pull/249))

### Changed

- **Breaking:** Rebuilds the relay store's query indexes on the first start, so limited queries return the newest events. There is no way back: 0.6.0 opens an upgraded store but finds no events in it, so back the store up first. ([#66](https://github.com/ohstr/ncli/pull/66))
- **Breaking:** Regroups the relay's `cache:` block: `topZapped` is now `zaps`, `search` is `profiles.search`, and the top-level `verificationWorkers` is `cache.profiles.checks.workers`. An old key in the config stops the relay at startup and names the new one, but an old variable such as `NCLI_CACHE_SEARCH_KEY` is ignored silently, so rename those yourself. ([#184](https://github.com/ohstr/ncli/pull/184), [#187](https://github.com/ohstr/ncli/pull/187), [#193](https://github.com/ohstr/ncli/pull/193), [#197](https://github.com/ohstr/ncli/pull/197))
- **Breaking:** Serves gift wraps (kind 1059) only to their recipient, logged in with NIP-42. Set `nip11.url`, without which no login works, or `recipientOnlyKinds: []` to serve them to anyone as before. ([#224](https://github.com/ohstr/ncli/pull/224), [#262](https://github.com/ohstr/ncli/pull/262))
- **Breaking:** Gives an invite code (REQ kind 28935) only to admins, roles allowed `createclaim`, and members when `membership.memberClaims` is on; before, anyone who could read got one. `memberClaims` is off by default when `membership_required` is set, on otherwise. ([#221](https://github.com/ohstr/ncli/pull/221), [#234](https://github.com/ohstr/ncli/pull/234), [#243](https://github.com/ohstr/ncli/pull/243))
- **Breaking:** Removes `relay stats`, `relay reindex` and `relay clear` and their HTTP routes; use `relay status`, `relay index rebuild` and `relay index drop`. `drop` takes only an index whose feature is off. ([#155](https://github.com/ohstr/ncli/pull/155), [#193](https://github.com/ohstr/ncli/pull/193))
- **Breaking:** Replaces the `top-zapped` cache query and its `get_top_zapped` alias with `zap-ranking`, which ranks one coin (`sats` or `loki`) over a window the relay offers. Any other cache action, window or coin is refused with `CLOSED`. ([#187](https://github.com/ohstr/ncli/pull/187))
- **Breaking:** Requires a body hash in requests to the relay's admin API and accepts each only once, so `ncli relay members`, `invites` and `roles` from 0.6.0 can't manage a 0.8.0 relay. Upgrade the CLI along with the relay. ([#85](https://github.com/ohstr/ncli/pull/85), [#117](https://github.com/ohstr/ncli/pull/117))
- **Breaking:** Moves AltZap events from kinds 5520, 5521 and 5523 to 9520, 9521 and 9523; the relay no longer indexes the old ones. ([#150](https://github.com/ohstr/ncli/pull/150))
- **Breaking:** Stops `id --save` printing the new private key, also in `--json` (`nsec`, `priv_hex`); add `--reveal` to get it. ([#130](https://github.com/ohstr/ncli/pull/130))
- **Breaking:** Changes exit codes that hid a failure: `find` and `dump` exit 7 when the relay refuses the read, unsupported `blossom` endpoints exit 8, and bare `ncli` exits 2. ([#103](https://github.com/ohstr/ncli/pull/103), [#117](https://github.com/ohstr/ncli/pull/117), [#244](https://github.com/ohstr/ncli/pull/244), [#250](https://github.com/ohstr/ncli/pull/250))
- **Breaking:** Asks for approval of every bunker request to sign kinds 0, 3 and 5 (profile, contacts, deletion), even when a saved grant names the kind. ([#204](https://github.com/ohstr/ncli/pull/204))
- **Breaking:** Refuses `circlehub1` strings without a Hub signature in `ncli decode`; ask the Hub for a new one. ([#200](https://github.com/ohstr/ncli/pull/200))
- **Breaking:** Writes `nrelay.log` as JSON lines, and logs each connection only at `logs.level: debug`. ([#168](https://github.com/ohstr/ncli/pull/168))
- **Breaking:** Moves `build/relay/` to `deploy/` and renames the files in `examples/relay/` by scenario; update paths that point at them. ([#114](https://github.com/ohstr/ncli/pull/114), [#224](https://github.com/ohstr/ncli/pull/224))
- **Breaking:** Adds a signer argument to the Go functions `client.Find`, `client.DumpFromTargets` and `client.PublishToTargets`; pass `nil` to keep the old behaviour. ([#139](https://github.com/ohstr/ncli/pull/139))
- Keeps the zap and profile indexes up to date by itself, as background jobs, and only while their feature is on. Profile search is rebuilt once after upgrading; Meilisearch 1.55 or later is recommended. ([#191](https://github.com/ohstr/ncli/pull/191), [#193](https://github.com/ohstr/ncli/pull/193), [#195](https://github.com/ohstr/ncli/pull/195), [#197](https://github.com/ohstr/ncli/pull/197))
- Counts followers and zaps received in the profile search score, weighted by who sent them. ([#184](https://github.com/ohstr/ncli/pull/184), [#187](https://github.com/ohstr/ncli/pull/187))
- Answers NIP-45 COUNT exactly for kinds-only filters, and marks a count that hit `max_limit` as `"approximate": true`. ([#187](https://github.com/ohstr/ncli/pull/187))
- Prints `<`, `>` and `&` as written in `--json` instead of `\u003c`, `\u003e` and `\u0026`. ([#250](https://github.com/ohstr/ncli/pull/250))
- Escapes control, bidi and look-alike characters from relays and other authors in text output, so remote text can't forge a line; `--json` is unchanged. ([#213](https://github.com/ohstr/ncli/pull/213), [#218](https://github.com/ohstr/ncli/pull/218))
- Builds with nmilat v0.5.0, Go 1.26.12 and `pion/dtls` v3.1.14, which fix known vulnerabilities in the standard library and in huddle calls. ([#134](https://github.com/ohstr/ncli/pull/134), [#181](https://github.com/ohstr/ncli/pull/181), [#262](https://github.com/ohstr/ncli/pull/262), [#264](https://github.com/ohstr/ncli/pull/264))

### Fixed

- Fixes browsers on any site but localhost being refused (HTTP 403) by `ncli relay`. ([#160](https://github.com/ohstr/ncli/pull/160))
- Fixes the relay starving reads or leaving events without an OK under heavy load; a request it can't serve within 10s now gets `error: relay busy`. ([#132](https://github.com/ohstr/ncli/pull/132), [#133](https://github.com/ohstr/ncli/pull/133))
- Fixes `id delegate` tokens failing NIP-26 verification; re-issue the ones you made with 0.6.0. ([#117](https://github.com/ohstr/ncli/pull/117))
- Fixes `prefs relays clear` wiping all of `prefs.yaml`, including the vault key. ([#117](https://github.com/ohstr/ncli/pull/117))
- Fixes `blossom upload` tokens that allowed uploading any blob, and tokens with no `server` tag. ([#117](https://github.com/ohstr/ncli/pull/117), [#224](https://github.com/ohstr/ncli/pull/224))
- Fixes `apply` sync dropping the connection or skipping events when the two sides differ by thousands of events. ([#189](https://github.com/ohstr/ncli/pull/189))
- Fixes `ncli bunker` pairing with real apps over `nostrconnect://`, and hearing nothing on relays that require NIP-42. ([#84](https://github.com/ohstr/ncli/pull/84), [#137](https://github.com/ohstr/ncli/pull/137))
- Fixes relay search returning the newest profiles first instead of the best match. ([#175](https://github.com/ohstr/ncli/pull/175))
- Fixes the relay marking working NIP-05 and lightning addresses as missing after a timeout or a block. ([#184](https://github.com/ohstr/ncli/pull/184))
- Fixes zap rankings counting invalid, self-paid or duplicate zaps, and adding sats and loki together. ([#184](https://github.com/ohstr/ncli/pull/184), [#187](https://github.com/ohstr/ncli/pull/187))
- Fixes the vault password prompt failing when an event is piped into the command. ([#206](https://github.com/ohstr/ncli/pull/206))

## [0.8.0-rc.55]

### Changed

- Bumps `github.com/ohstr/nmilat` to `v0.5.0-rc.55`: relay URLs in NIP-42 AUTH match by host, port and path, and messages a relay sends are size-limited. ([#262](https://github.com/ohstr/ncli/pull/262))

### Fixed

- Fixes `ncli relay` giving no sign that NIP-42 AUTH fails for every client when `nip11.url` is not set: it now warns at startup and in `ncli relay --check`. The warning names what stops working (gift wraps, private groups, protected events, invites) and how to fix it. ([#262](https://github.com/ohstr/ncli/pull/262))

### Security

- Builds with Go 1.26.11 (GO-2026-6859) and a gorilla/websocket with random mask keys (GO-2026-6278). ([#262](https://github.com/ohstr/ncli/pull/262))

## [0.8.0-rc.54]

### Added

- Adds a control plane to the huddle `/rtc` door on `ncli relay`: a client announces `media` (mic, camera or screen share `live`/`off`) and says `leave` before hanging up, the relay fans both out with each peer's media also listed on `joined`, and `left` now carries `reason` (`leave`, `evicted` or `dropped`). A stopped camera or a hang-up no longer looks like a lost connection to the other side; `joined` lists `features` so clients can tell. ([#253](https://github.com/ohstr/ncli/pull/253))

### Fixed

- Fixes WebRTC huddle peers on `ncli relay` never hearing about anyone else joining or leaving: the room's control messages were discarded for them. Revoking a peer's relay membership now also closes its WebRTC session instead of leaving it connected outside the room. ([#253](https://github.com/ohstr/ncli/pull/253))
- Fixes the relay's own NIP-66 stats (kind 30166) keeping stale zap totals until another event arrived, when the zap ranking refreshed after the stats were published. ([#258](https://github.com/ohstr/ncli/pull/258))
- Fixes `ncli bunker` sometimes missing its identity's profile name and NIP-05 when a relay sent the profile and EOSE together. ([#260](https://github.com/ohstr/ncli/pull/260))

## [0.8.0-rc.53]

### Changed

- Bumps `github.com/ohstr/nmilat` to `v0.5.0-rc.54`: a private-transport item whose `params` is present but not an object (a literal `null`, string, number or array) is now refused at serve and build time, closing a cross-implementation `ph`-mismatch (nmilat NMILAT-0010). Also carries nmilat rc.50-rc.54.

## [0.8.0-rc.52]

### Added

- Adds a warning, logged once per peer, when per-IP limits are set and a request carries `X-Forwarded-For` or `X-Real-IP` from a peer not in `limits.trustedProxies`: every client behind it shares one per-IP limit. ([#251](https://github.com/ohstr/ncli/pull/251))

### Changed

- Changes NIP-86 to count against `limits.http`: per IP, and per signer when `perPubkey` is set, but never the admins (relay key, `nip86.admins`), so a flood sharing their IP can't lock them out. A replayed header spends only the IP's budget, and a refusal is a 429 with `Retry-After`. ([#250](https://github.com/ohstr/ncli/pull/250), [#251](https://github.com/ohstr/ncli/pull/251))
- Changes the shipped public configs and the recommended `limits:` block to allow 300 reads a minute per IP (burst 600) instead of 60, and 120 HTTP requests a minute instead of 60. ([#251](https://github.com/ohstr/ncli/pull/251))
- Changes the release workflow to fail when GoReleaser finishes without pushing `ghcr.io/ohstr/ncli:<version>`, which the release's own pins name. ([#251](https://github.com/ohstr/ncli/pull/251))
- Changes the JSON every command prints to keep `<`, `>` and `&` as written instead of `\u003c`, `\u003e` and `\u0026`, such as `group:<kind>` in `relay --check --json`'s warnings. ([#250](https://github.com/ohstr/ncli/pull/250))
- Changes releases to ship pinned to themselves: the release workflow refuses to tag unless every relay image pin (chart, stacks, examples, rigs) names the version being released. Before, a release always pinned the one before it. ([#249](https://github.com/ohstr/ncli/pull/249))
- Changes the public example relay configs and the public-search stack to ship with the recommended `limits:` block, so they no longer start with "no rate limits configured". ([#249](https://github.com/ohstr/ncli/pull/249))

### Fixed

- Fixes the Helm chart (now 0.3.1) and Compose stacks running the rc.50 relay image, which lacks rc.51's fixes and ignores its new keys (`limits`, `listen`, `membership.roles`, `groups.create`). They now run 0.8.0-rc.52, and the chart's notes say which image it runs. ([#249](https://github.com/ohstr/ncli/pull/249))
- Fixes the relay publishing each hosted group's kind 39001 and 39003 under the default moderation policy at every start before applying `groups.roles` and `groups.roleDescriptions`, which briefly dropped every non-admin role from the group's admin list. Both are now in place before startup republishes them (nmilat v0.5.0-rc.52). ([#251](https://github.com/ohstr/ncli/pull/251))
- Fixes the NIP-86 IP block not covering the HTTP bridge for some requests; only NIP-86 itself, at `/`, now stays reachable from a blocked IP. ([#250](https://github.com/ohstr/ncli/pull/250))
- Fixes a banned key joining calls when `huddle.requireMembership` is off; a ban now refuses joins either way. ([#250](https://github.com/ohstr/ncli/pull/250))
- Fixes `blossom list --all` reporting `unsupported` (exit 8) when another server failed with a retryable network error, and failing when a server answered with no blobs. It now fails only if no server answered, as `network` if any failure was retryable. ([#250](https://github.com/ohstr/ncli/pull/250))
- Fixes `blossom mirror` reporting a 404 whose reason says the source couldn't be fetched as `unsupported`; it is now `not_found`, while a bare 404, or one like "unknown URL path", stays `unsupported`. ([#250](https://github.com/ohstr/ncli/pull/250), [#251](https://github.com/ohstr/ncli/pull/251))
- Fixes NIP-86's rate-limit (429) and failed-login (401) answers lacking the CORS headers of `nip86.allowedOrigins`, which hid them from a browser app. ([#251](https://github.com/ohstr/ncli/pull/251))
- Fixes unknown config keys being reported lowercased (`pprofadr`); they are now named as the file writes them. A role id with a dot gets its own error instead of an unknown key. ([#250](https://github.com/ohstr/ncli/pull/250))
- Fixes `nip11.limitation.min_pow_difficulty` and `nip11.supported_nips` failing `--check` with no hint; the error now says to use `pow.min`, and that the relay computes `supported_nips`. ([#250](https://github.com/ohstr/ncli/pull/250))

## [0.8.0-rc.51]

### Added

- Adds roles that carry tasks (`membership.roles`): each NIP-43 role lists what its members may do, such as NIP-86 methods (`createclaim`, `banpubkey`), Blossom uploads, joining calls or creating groups (`groups.create`), and NIP-86 `supportedmethods` tells each caller its own set. Without `membership.roles` or `membership.members`, existing settings behave as before except for the changes listed under Changed. ([#243](https://github.com/ohstr/ncli/pull/243))
- Adds unknown-key reporting to the relay config: `ncli relay --check` fails (`invalid_input`) naming every key the relay doesn't know, such as a typo, and a normal start logs a warning for each, on stderr and in the log file; a key left with no value counts too. ([#236](https://github.com/ohstr/ncli/pull/236))
- Adds `listen` (host:port) to the relay config, to bind one address instead of every interface on `port`. When set it wins over `port`, the admin listener's default port and the admin commands follow it, and `--check` rejects a host that does not resolve; `NCLI_LISTEN`/`NCLI_PORT` now reach the relay even with no such key in the file. ([#237](https://github.com/ohstr/ncli/pull/237))
- Adds opt-in rate limits to the relay (`limits`): EVENT, REQ/COUNT, the HTTP bridge and Blossom per pubkey and per IP, plus connections per IP, with members optionally exempt and refusals counted in `ncli_relay_rate_limited_total`. A limit left unset is no limit, and a public relay without any, or a per-pubkey limit that never applies, gets a warning, also listed in `relay --check --json`'s `"warnings"`. ([#241](https://github.com/ohstr/ncli/pull/241))
- Adds a warning, at startup and in `relay --check`, when `listen` is on loopback with per-IP limits but `limits.trustedProxies` doesn't cover that address: behind a local reverse proxy every client would share one per-IP limit. ([#245](https://github.com/ohstr/ncli/pull/245))

### Changed

- Changes the Helm chart (now 0.2.0) and Compose stacks to pin their images: MinIO by digest, and the relay to the release candidate `0.8.0-rc.50` instead of `latest`, which was the 0.6.0 release. The relay pin moves to each new release. ([#235](https://github.com/ohstr/ncli/pull/235))
- Lets a chart image take an optional `digest`, and adds the pinned MinIO digest only to the default image: pin a mirror or another tag with an exact `tag` or its own `digest`. `helm upgrade --reuse-values` keeps an older chart's images, so use `--reset-then-reuse-values`. ([#235](https://github.com/ohstr/ncli/pull/235))
- Changes `membership.memberClaims`, when unset, to follow `nip11.limitation.membership_required`: on a relay with `membership_required` and NIP-86 enabled, a member's `createclaim` is now refused (401) and only admins mint invites. Set `memberClaims: true` to keep the old behaviour. ([#234](https://github.com/ohstr/ncli/pull/234))
- Changes a NIP-43 invite request (REQ kind 28935) to need `createclaim`, as NIP-86 `createclaim` does: it now gives a code only to admins, members when `memberClaims` is on, and roles that list it. Before, any connection allowed to read got one. ([#243](https://github.com/ohstr/ncli/pull/243))
- Changes `huddle.requireMembership` to admit the relay's admins (`nip11.pubkey`, `nip86.admins`) even when they are not members. ([#243](https://github.com/ohstr/ncli/pull/243))
- Changes a banned member to lose `createclaim` (NIP-86 and invite requests) and joins to calls under `huddle.requireMembership`. Before, the ban only stopped its events and Blossom uploads. ([#243](https://github.com/ohstr/ncli/pull/243))
- Changes NIP-43 role ids to be stored lowercase: `createrole`, `assignrole`, enrolling and invites lowercase them, and `unassignrole host` also removes `Host`. ([#243](https://github.com/ohstr/ncli/pull/243))

### Fixed

- Fixes the relay's Blossom answering 404 for a blob at the root (`/<sha256>`), where BUD-01 serves it; `/media/<sha256>` still works. `ncli blossom download` of a full URL now fetches that URL first, then asks servers by hash, and reports a URL serving other bytes as `not_found`. ([#244](https://github.com/ohstr/ncli/pull/244))
- Fixes `ncli blossom list`, `upload --optimize` and `mirror` reporting a server without that endpoint as `not_found` or a retryable `network` error; they now report `unsupported` (exit 8), and the relay says those endpoints are not supported. A 3xx, 405 or 501 from any Blossom endpoint is now `unsupported` too, where it was `network` or `invalid_input`. ([#244](https://github.com/ohstr/ncli/pull/244))
- Fixes `relay --check --json` listing `"warnings": []` while logging that `port` is ignored because `listen` is set (or that `pow.strict` has no `pow.min`); it now lists every config warning, and startup logs each once. ([#245](https://github.com/ohstr/ncli/pull/245))
- Fixes the Blossom blob URLs the relay returns having no file extension, which BUD-02 requires: they now end in one for the blob's type, or `.bin` when it is unknown (nmilat v0.5.0-rc.51). ([#243](https://github.com/ohstr/ncli/pull/243))
- Fixes `POST /events` accepting a non-member's event into a private, closed or restricted NIP-29 group; it now refuses it (403) as the WebSocket does, and refuses group moderation kinds and requests (9000-9022) with a 400, since they only work over a WebSocket (nmilat v0.5.0-rc.51). ([#246](https://github.com/ohstr/ncli/pull/246))
- Fixes the relay's Blossom serving a blob, with whatever type its uploader gave, as a page on the relay's own origin: every blob now comes with `nosniff` and a sandboxing CSP, an untyped blob is `application/octet-stream`, and anything but images, audio, video and plain text downloads as an attachment (nmilat v0.5.0-rc.51). ([#246](https://github.com/ohstr/ncli/pull/246))
- Fixes NIP-86 `allowpubkey` on someone already a member, which re-enrolled them and dropped their roles: it now leaves the member unchanged. ([#243](https://github.com/ohstr/ncli/pull/243))

## [0.8.0-rc.50]

### Added

- Adds option details to `ncli form` (NIP-PF `detail` tags): a spec option's `detail`, or the `form create` prompt, says what choosing it does. `form show` and `form respond` print it under the option, and `--json` includes it. ([#227](https://github.com/ohstr/ncli/pull/227))

### Fixed

- Fixes GO-2026-6888 (excessive memory use decompressing a crafted brotli stream) by moving to brotli v1.2.7. ([#227](https://github.com/ohstr/ncli/pull/227))

## [0.8.0-rc.49]

### Added

- Adds `POST /count` (NIP-45) to the relay's HTTP bridge (`httpBridge.count.enabled`), with the same rules as `POST /query`. ([#224](https://github.com/ohstr/ncli/pull/224))
- Adds seat notices (`groups.membershipNotices`): the relay tells a member, live, when they gain or lose a seat in a group. Only that member and relay admins can read one. ([#224](https://github.com/ohstr/ncli/pull/224))
- Adds presence (`presence.enabled`): `POST /query` for kind 40902 answers whether each author is online. ([#224](https://github.com/ohstr/ncli/pull/224))
- Adds Blossom on the relay's own origin (`blossom`): members upload, anyone or only members download, and files live in a directory or MinIO. ([#224](https://github.com/ohstr/ncli/pull/224))

### Changed

- Changes `build/relay/` to `deploy/`: one Helm chart with optional Meilisearch and MinIO, and a ready-to-run stack per kind of relay (`dev`, `personal`, `public-search`, `community`). Secrets reach the relay as `NCLI_*` variables. ([#224](https://github.com/ohstr/ncli/pull/224))
- Changes the relay to serve gift wraps (kind 1059) only to a reader logged in (NIP-42) as their recipient, so a signer policy must allow kind 22242 for its key to read them. `recipientOnlyKinds: []` restores the old behaviour. ([#224](https://github.com/ohstr/ncli/pull/224))

### Fixed

- Fixes `ncli blossom` signing tokens with no `server` tag, which servers that check it refuse. ([#224](https://github.com/ohstr/ncli/pull/224))
- Fixes the Docker Compose stacks never turning on profile search: they set variables the relay doesn't read. ([#224](https://github.com/ohstr/ncli/pull/224))

## [0.8.0-rc.48]

### Added

- Adds `dm react` and `dm unreact`: NIP-25 reactions and their NIP-09 retractions inside NIP-17 gift wraps, to the conversation's participants and a copy to yourself. `dm read` shows them as `reaction` / `delete` entries, and `--fold` applies the deletions (each only to its own author's events) and folds reactions into the messages they react to. ([#209](https://github.com/ohstr/ncli/pull/209))
- Adds the signer's `nipoa_attest` method and `attest` rule (`subordinates`, a required `max_until`, `kinds`): an attestation is signed only when such a rule allows it, so existing policies refuse every one. `signer check --method nipoa_attest --subordinate --conditions` decides one offline. ([#208](https://github.com/ohstr/ncli/pull/208))
- Adds `ncli id attest`, which signs a NIP-OA owner attestation with `--identity` or through `--signer` and prints the `auth` tag, verified. ([#208](https://github.com/ohstr/ncli/pull/208))
- Adds `ncli form create/list/show/respond/withdraw/result`: NIP-PF forms (kinds 1069, 1019, 1070) -- questions with the recommended option and why, notes required on some options, defaults, quorum and an end, answered in one response and closed by the author with a result (decided, default, cancelled). A form is private (`--to`: gift-wrapped to each responder and to you), in a NIP-29 group (`--group --relay`) or public; `respond` refuses a response the form doesn't accept before anything is sent. Every rule is nmilat's `nippf`. ([#218](https://github.com/ohstr/ncli/pull/218))
- Adds the `ncli-forms` skill. ([#218](https://github.com/ohstr/ncli/pull/218))
- Adds labels to `dm` and `form`: an event's `t` tags print as `#label` (printable ASCII, every other rune escaped) after the author and before the subject or title, and `dm send --label` sets them. ([#218](https://github.com/ohstr/ncli/pull/218))
- Adds `--auth` (and `NCLI_AUTH_TAG`) to every command that signs through `--signer`: a NIP-OA `auth` tag, checked against the signer's key, added to every event it signs whose kind and time its conditions allow -- on a DM's or a private form's rumor too, inside the seal; never on a seal, a gift wrap or a NIP-42 login event. ([#218](https://github.com/ohstr/ncli/pull/218))
- Adds the signer selector `tags_one`: the event must carry exactly one tag of each named key, with a listed value. Unlike `tags`, an event with a second same-named tag doesn't match, so a NIP-42 login can be bound to one relay. The example policies use it for `relay`. ([#212](https://github.com/ohstr/ncli/pull/212))
- Adds `ncli nip98 <url> <method>`, which prints a NIP-98 `Authorization` header signed with `--identity` or through `--signer`; `--payload-file` binds the request body. ([#211](https://github.com/ohstr/ncli/pull/211))
- Adds NIP-OA attestations to `dm read`, `dm verify`, `groups read`/`feed` and the `form` commands: an `auth` tag is checked, `--json` gives `attested_by`, `attest_valid` and `attest_trusted`, and text output shows `[agent of <owner>]` for an owner named in `--trust-owners` (word: `--attest-label`), `[attested by <owner>, owner not trusted]` or `[invalid attestation]`, in the client's column after the author. ([#219](https://github.com/ohstr/ncli/pull/219))

### Changed

- Changes subjects, titles and message lines to print a non-ASCII letter that sits beside ASCII letters as an escape (look-alikes such as a Cyrillic `е`), collapse padding, and cap titles at 200 runes. ([#218](https://github.com/ohstr/ncli/pull/218))

### Fixed

- Fixes ncli's own NIP-98 headers (relay admin, huddle) tagging their anti-replay value `nonce`, which NIP-13 reads as a proof-of-work claim, so a socket signer's client refused them. They tag `salt`, as nmilat's `nip98.Sign` does; verifiers never read it, so old and new headers interoperate. ([#207](https://github.com/ohstr/ncli/pull/207))
- Fixes the signer charging an `unwrap_from` rule's rate before it knew the seal's author, so gift wraps from anyone could use up a listed sender's rate. The rate is charged only for a wrap the rule releases; refused wraps are remembered and refused again without decryption; `dm read` retries a wrap refused for rate instead of skipping it. ([#214](https://github.com/ohstr/ncli/pull/214))
- Fixes text output printing fields a relay or another author controls (message content and subject, reactions, group, space and profile fields, decoded NIP-19/token identifiers, relay hints and labels, identity relays, NIP-85 stat values, every relay publish result, and Blossom server responses and blob listings) raw: control, separator and format characters (bidi, zero-width, tags) and invalid UTF-8 now print as Go escapes, and multi-line content stays indented, so remote text can't forge a line, move the cursor or reorder what the terminal shows. `--json` is unchanged. ([#213](https://github.com/ohstr/ncli/pull/213))
- Fixes `find -f` and `dm read -f` losing messages: a gift wrap that didn't open (or was dated in the future) no longer moves the resume point, a saved resume point ahead of now is dropped, and a resubscription pages back through a relay's stored events past its per-request cap, so a backdated wrap under a flood is still delivered. ([#216](https://github.com/ohstr/ncli/pull/216))

## [0.8.0-rc.47]

### Added

- Adds the proposed NIP-86 `createclaimwithlimits` and `getclaim` methods, so a host's app can mint an invite with an explicit per-code expiry or use-limit and read any code's state back. `ncli relay invites create` gains `--expires-at` and `--no-expiry`, and `ncli relay invites get <code>` shows a code's claim, expiry, max-uses and uses, including expired or used-up ones. ([#221](https://github.com/ohstr/ncli/pull/221))
- Adds the `membership.inviteMaxTTL` (default 30 days) and `inviteAllowNoExpiry` (default false) config keys, which cap how far an absolute expiry may be set and gate never-expiring codes. A requested limit outside policy is refused, never silently clamped. ([#221](https://github.com/ohstr/ncli/pull/221))
- Adds NIP-43 member claims: with `membership.memberClaims` (default true), a plain member — not only an admin — may mint an invite via `createclaim`, scoped to just `createclaim` and `supportedmethods`. Set it false to keep the Relay Management API admin-only. ([#221](https://github.com/ohstr/ncli/pull/221))

### Fixed

- Fixes the vault password prompt failing with `inappropriate ioctl for device` when the event is piped into a signing command (e.g. `ncli event new … | ncli publish -e - --signer <label>`). The prompt now reads from the controlling terminal, like ssh/sudo, and falls back to a clear "set NCLI_VAULT_PASSWORD" error when no terminal is available instead of the cryptic ioctl one. ([#206](https://github.com/ohstr/ncli/pull/206))

## [0.8.0-rc.46]

### Fixed

- Fixes a NIP-46 consent flaw where approving a bunker `connect` silently granted every permission the app requested, permanently, even for an "Approve Once". The approval now shows the requested scope, "Approve Once" remembers nothing, and sensitive kinds (0/3/5 -- identity, contacts, deletion) always require per-request consent. ([#204](https://github.com/ohstr/ncli/pull/204))

## [0.8.0-rc.45]

### Changed

- Builds with nmilat v0.5.0-rc.47, which renames a circlehub1 connection's
  fields and refuses unsigned cash tokens and connections. `event validate`
  checks an AltZap receipt by rules 1-9 (`ValidateAltZapReceiptForRelay`),
  offline, as it does NIP-57's receipts; rule 10 needs the LNURL server.

## [0.8.0-rc.44]

### Added

- Adds the signer's `nip44_message_keys` method and `unwrap_from` rule: one message's keys for a proof, and opening a gift wrap only when it holds a seal from a listed sender. Both are denied unless a rule names them, so existing policies behave the same. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `find -f/--follow`, which keeps the subscription open on every relay and prints each new event once as a JSON line, reconnecting when a relay drops. `--state` records what was printed, so a restart resumes without gaps or repeats. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `-S` as the short form of `--since` on `find`, `dump` and `miner check`. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `ncli dm send/read/prove/verify`: NIP-17 private messages sealed and opened through `--signer`, so the key can stay in `ncli signer serve`. `read` opens only `--from` senders' seals, and `prove` gives a third party one message to check with `verify`, with no key that opens any other. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `event wrap`, which seals and gift-wraps any event, and `--signer`/`--from` on `event unwrap`, which opens only the named senders' seals. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `event react`, `reply`, `post`, `repost` and `delete`, signed through `--signer`. A reply is threaded the way its target's kind expects, and a reaction or reply to a group message carries the group's `h` tag. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `groups send`, `groups read` and `groups feed`: post a chat message, read a group (`--thread`, `-f/--follow`, `--state`), or read what mentions you across your groups, as the same message shape as `dm read`. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `--signer` to every `groups` command, so a group write or a private group's read can go through a socket signer or bunker instead of a key held here. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds npub, nprofile, nip-05 and vault labels wherever a person is named: `find`/`dump --authors`, `--tag p=`, `groups members add/remove`, `groups list --member`, `relay members show/add/remove` and `signer check`; `bunker sessions` takes an npub. Hex is unchanged, and a value that names no one is still sent as given or refused as before. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds the `ncli-messaging` skill and `examples/signer/messaging-policy.yaml`, a signer policy for an agent that messages people. ([#199](https://github.com/ohstr/ncli/pull/199))
- Adds `profile set`, `profile relays set`, `profile follow/unfollow` and `profile mute/unmute`. Each reads your current version and changes only what you name, and nothing is published unless every relay answers, or without `--create` when none has one. ([#199](https://github.com/ohstr/ncli/pull/199))

### Changed

- Changes `event unwrap` to refuse a message whose id doesn't match its content. ([#199](https://github.com/ohstr/ncli/pull/199))
- Changes the signer to accept a kind 13 seal backdated by up to 2 days, as NIP-59 requires, where other kinds keep the policy's age limit. ([#199](https://github.com/ohstr/ncli/pull/199))
- Builds with nmilat v0.5.0-rc.43, which adds signer-based gift wraps, message keys and the NIP builders these commands use, and fixes a relay deadlock when a multi-tag query ran while a write grew the store. ([#199](https://github.com/ohstr/ncli/pull/199))

## [0.8.0-rc.43]

### Added

- Adds `cache.profiles.search.batchSize` (default 10000, with each request capped at about 50 MB) and `maxInFlight` (default 4). A rebuild and the live queue keep several requests enqueued so Meilisearch indexes them in one pass, and a large relay's search keeps up. ([#197](https://github.com/ohstr/ncli/pull/197))
- Adds `cache.profiles.search.searchAbout` (default true), which leaves profiles' about text out of search when false. ([#197](https://github.com/ohstr/ncli/pull/197))
- Adds the last Meilisearch batch's duration and slowest step to the dashboard's search card, plus a warning when search's queue has grown faster than profiles were applied for 30 minutes. ([#197](https://github.com/ohstr/ncli/pull/197))

### Changed

- Changes the search index so `id` and `npub` are no longer searchable, filters are equality-only and facet search is off, and a hex, npub or nprofile query fetches that profile directly. Each write is much cheaper on a large index, which is rebuilt once after upgrading. ([#197](https://github.com/ohstr/ncli/pull/197))
- Changes the relay to rebuild search into a new index when its Meilisearch settings change, instead of changing the live index's settings at startup. ([#197](https://github.com/ohstr/ncli/pull/197))
- Changes a search rebuild to read only profiles, through the store's kind index, and to report progress as profiles applied out of all stored profiles. ([#197](https://github.com/ohstr/ncli/pull/197))
- Changes the dashboard to show a search rebuild as profiles applied out of the total, estimate time left from the recent pace, and label search's backlog as events of any kind. ([#197](https://github.com/ohstr/ncli/pull/197))
- Moves the relay's ncli and nmilat versions from the dashboard's top bar to its footer. ([#197](https://github.com/ohstr/ncli/pull/197))
- Recommends Meilisearch 1.55 or later, and documents upgrading its database with `--upgrade-db`. ([#197](https://github.com/ohstr/ncli/pull/197))
- Builds with nmilat v0.5.0-rc.42, which keeps several search batches in flight and reads profiles through the kind index. ([#197](https://github.com/ohstr/ncli/pull/197))

## [0.8.0-rc.42]

### Changed

- Changes a panic in an index job to fail that job, retried with the usual backoff, instead of stopping the relay. ([#195](https://github.com/ohstr/ncli/pull/195))
- Changes the relay to park an index job that it died during 3 times in a row within an hour, instead of resuming it on every start; `relay index list` and the dashboard say so, and `relay index rebuild` (or `drop`) starts it over. ([#195](https://github.com/ohstr/ncli/pull/195))
- Changes search's own rebuild and rescore to wait while the zaps or stats index is rebuilt or caught up, since search scores read them. ([#195](https://github.com/ohstr/ncli/pull/195))
- Builds with nmilat v0.5.0-rc.40, which fixes an index rebuild panicking (index out of range [-1]) and freeing old index data making no progress on a busy store. ([#195](https://github.com/ohstr/ncli/pull/195))

## [0.8.0-rc.41]

### Added

- Adds the relay's own index upkeep: each index is caught up after its feature was off, rebuilt when it can't be trusted, rescored when scoring changes and freed of old data, as jobs with a trigger, progress and a one-line summary kept across restarts. Readers keep the previous data meanwhile, and no index job holds writes up for more than 25 ms. ([#193](https://github.com/ohstr/ncli/pull/193))
- Adds the `index_state`, `index_entries`, `index_behind`, `index_queued` and `index_txn_seconds` metrics, and `kind` and `trigger` labels on `job_runs_total`. ([#193](https://github.com/ohstr/ncli/pull/193))
- Adds the relay's ncli and nmilat versions to the dashboard header; through `ncli relay dashboard` it warns when the CLI is another build. ([#193](https://github.com/ohstr/ncli/pull/193))

### Changed

- Changes `relay index rebuild` and `drop` to print the plan, live progress and what changed; `--json` returns the job at once, `--wait` or `--follow` watch it, and `--detach` returns in text mode. A job that ends unsuccessfully fails the command, and a no-op says so. ([#193](https://github.com/ohstr/ncli/pull/193))
- Changes `relay index list` to show each index's state, exact entries, how far behind it is and what happens next, and `relay jobs` to show who started a job, why, and what it did. ([#193](https://github.com/ohstr/ncli/pull/193))
- Changes the dashboard's Indexes panel to show state badges, live progress for the relay's own jobs, and outcomes that stay on screen; a rebuild shows its plan first and a drop asks for the index name. ([#193](https://github.com/ohstr/ncli/pull/193))
- Changes search to follow the store, so profiles stored while search was off, dropped from a full queue or deleted reach Meilisearch, each write counting once Meilisearch applied it. A replaced Meilisearch index or new scoring settings rebuild it on their own. ([#193](https://github.com/ohstr/ncli/pull/193))
- Changes `relay index drop` to take only an index whose feature is off; an index in use is rebuilt instead. ([#193](https://github.com/ohstr/ncli/pull/193))
- Removes `relay index rebuild --fresh`, since every rebuild builds a new index and swaps it in, and search's `batchSize` and `queueSize`, which now fail startup. Also removes the `verify_dropped_total`, `search_index_queue_depth` and `search_index_dropped_total` metrics. ([#193](https://github.com/ohstr/ncli/pull/193))
- Builds with nmilat v0.5.0-rc.39. ([#193](https://github.com/ohstr/ncli/pull/193))

### Fixed

- Fixes `relay index drop` reporting success while the drop still ran, and index counts that didn't change after a rebuild or drop. ([#193](https://github.com/ohstr/ncli/pull/193))
- Fixes a rebuild putting back a zap or follow deleted while it ran, and a contact list losing the follows it shares with an older one. ([#193](https://github.com/ohstr/ncli/pull/193))
- Fixes a profile the relay rejected as older still reaching search. ([#193](https://github.com/ohstr/ncli/pull/193))

## [0.8.0-rc.40]

### Changed

- Changes the relay to keep its zap and stats indexes only while their feature is on (`cache.zaps`; writable `cache.profiles.search` or `cache.profiles.stats`), saving their write and rebuild work otherwise; `sync`, `stream` and `inspect` stores keep neither. Turning a feature on builds its index once in the background on the next start; turning it off keeps the data, with a startup warning, until `ncli relay index drop zaps|stats` removes it. ([#191](https://github.com/ohstr/ncli/pull/191))
- Changes `relay index list`, `relay status` and the dashboard to show each index's `state` (`disabled`, `stale`, `building`, `ready`) and `has_data`, and lets `relay index drop` remove what a disabled zaps or stats index still holds. ([#191](https://github.com/ohstr/ncli/pull/191))
- Changes `relay verify` to report `stats: null` when profile stats and search are off, instead of zeros. ([#191](https://github.com/ohstr/ncli/pull/191))
- Builds with nmilat v0.5.0-rc.38. ([#191](https://github.com/ohstr/ncli/pull/191))

### Fixed

- Fixes follower counts in profile stats doubling when a contact list and its replacement arrived together. ([#191](https://github.com/ohstr/ncli/pull/191))

## [0.8.0-rc.39]

### Changed

- Changes `maxReconcileRounds`' default for `apply` sync from 20 to 1000, since a large diff now takes many small rounds. Hitting the cap says the sync is partial. ([#189](https://github.com/ohstr/ncli/pull/189))
- Builds with nmilat v0.5.0-rc.37. ([#189](https://github.com/ohstr/ncli/pull/189))

### Fixed

- Fixes `apply` sync dropping the connection mid-sync when the two sides differ by thousands of events, as against strfry relays like relay.nostr.net: each NIP-77 message now stays under 30 000 bytes. ([#189](https://github.com/ohstr/ncli/pull/189))
- Fixes `apply` sync skipping events when `pullBatchSize` is above the relay's `max_limit`: what a batch didn't return is asked for again, and events the relay never serves are counted in a warning. ([#189](https://github.com/ohstr/ncli/pull/189))

## [0.8.0-rc.38]

### Added

- Adds the relay's own NIP-66 stats: with `cache.relay.stats.enabled` (needs `nip11.privkey` and `nip11.url`) the relay publishes a kind 30166 about itself with its NIP-11 document, supported NIPs, requirements, NIP-86 kind rules, and `count` tags (`events`, `authors`, plus `profiles` with search or stats on and `zap-receipts` with zaps on), per-coin `total` zap tags and the zap-ranking windows and coins. It republishes, at most every `interval`, only when something changed, so subscribers get each version live. ([#187](https://github.com/ohstr/ncli/pull/187))
- Adds `cache.zaps`, the signed `zap-ranking` cache action: `windows` (first is the default, `all` allowed) and `coins` (`sats`, `loki`) a client may ask for, `limit`/`maxLimit`, and `refresh`. One coin per list, whole units, computed once per refresh for every window. ([#187](https://github.com/ohstr/ncli/pull/187))
- Adds per-coin NIP-85 amounts: `zap_amt_recd_loki`/`zap_amt_sent_loki` beside the sats `zap_amt_recd`/`zap_amt_sent`. ([#187](https://github.com/ohstr/ncli/pull/187))

### Changed

- Changes the relay's `cache` block, grouped by what depends on what: `cache.profiles.search` (its Meilisearch settings under `meilisearch`, `batchSize`, `queueSize`), `cache.profiles.stats`, `cache.profiles.checks`, `cache.profiles.scoring`, `cache.zaps` and `cache.relay.stats`. The old keys (`cache.topZapped`, `cache.search`, `cache.profileStats`, `cache.verification`, `cache.scoring`, `verificationWorkers`, `index_name`, `batch_size`, `max_ch_size`) fail startup with `usage` naming the new key. ([#187](https://github.com/ohstr/ncli/pull/187))
- Removes the `top-zapped` cache action; use `zap-ranking`. Any unknown cache action is refused with `CLOSED invalid:`. ([#187](https://github.com/ohstr/ncli/pull/187))
- Changes the social score to count sats only. ([#187](https://github.com/ohstr/ncli/pull/187))
- Changes NIP-45 COUNT to answer a kinds-only (or empty) filter exactly from the relay's counters, past `max_limit`, and to mark a count that hit `max_limit` `"approximate": true`. ([#187](https://github.com/ohstr/ncli/pull/187))
- Changes the dashboard and `relay index list` to read index estimates from the relay's counters or a one-minute cache, instead of counting or calling Meilisearch on every poll. ([#187](https://github.com/ohstr/ncli/pull/187))
- Builds with nmilat v0.5.0-rc.36. ([#187](https://github.com/ohstr/ncli/pull/187))

### Fixed

- Fixes the dashboard's `stats` index showing a count on a relay with profile stats off: like `search` and `zaps`, it's now unavailable unless `cache.profiles.search` or `cache.profiles.stats` is enabled, and says so. ([#187](https://github.com/ohstr/ncli/pull/187))
- Fixes zap amounts in sats and loki being added together in the zap ranking, NIP-85 amounts and profile scores. ([#187](https://github.com/ohstr/ncli/pull/187))
- Fixes a ranking `window` like `7d` from a client silently becoming 24h, and a bad configured window only logging a warning. ([#187](https://github.com/ohstr/ncli/pull/187))

## [0.8.0-rc.37]

### Changed

- Changes the dashboard header to name the signed-in admin by NIP-05 when the relay has verified one, else by npub, never by hex pubkey. ([#186](https://github.com/ohstr/ncli/pull/186))

### Fixed

- Fixes the dashboard's time range looking like it does nothing on a relay up less than the range: metrics live in memory and start over on restart, so the page now says "history since HH:MM" when the range reaches past them. ([#186](https://github.com/ohstr/ncli/pull/186))
- Fixes the admin listener counting a request with no credentials (every dashboard load before sign-in) as a failed login, which locked an admin out with 429 after ten page loads in a minute. ([#186](https://github.com/ohstr/ncli/pull/186))

## [0.8.0-rc.36]

### Added

- Adds `ncli relay --config <file> --check`, which validates the config the way startup does and exits without starting the relay. ([#185](https://github.com/ohstr/ncli/pull/185))

### Changed

- Rejects a `cache.profileStats.maxTargets` larger than `nip11.limitation.max_message_length` allows (~67 bytes per `#d` pubkey) at startup. ([#185](https://github.com/ohstr/ncli/pull/185))
- Builds with nmilat v0.5.0-rc.35. ([#185](https://github.com/ohstr/ncli/pull/185))

### Fixed

- Fixes `ncli relay index list`, `relay status`, `relay index rebuild --dry-run` and the dashboard's index panel failing with EOF on a relay with `cache.search` enabled: listing indexes panicked on an uninitialized Meilisearch client. An unreachable Meilisearch now shows as `unreachable`. ([#185](https://github.com/ohstr/ncli/pull/185))
- Fixes `ncli relay status` failing entirely when the index list fails; it shows the metrics and the index error. ([#185](https://github.com/ohstr/ncli/pull/185))
- Fixes a panic in an admin API handler dropping the connection; the relay logs it and answers a JSON 500, and the CLI no longer asks whether the relay is running when it's up but failed or hung up. ([#185](https://github.com/ohstr/ncli/pull/185))
- Fixes the relay's profile checks crashing it on a panic, and client mistakes (malformed `authors`, oversized messages, resets) and HTTP/2 client noise being logged at error or bypassing the relay log. ([#185](https://github.com/ohstr/ncli/pull/185))

## [0.8.0-rc.35]

### Added

- Adds NIP-85 profile stats to `ncli relay`: with `cache.profileStats.enabled`, a REQ for kind 30382 with `#d` pubkeys gets relay-signed rank, followers, following and zaps received/sent. `ncli profile` shows a relay's stats on its card. ([#184](https://github.com/ohstr/ncli/pull/184))
- Adds `ncli relay verify <pubkey|npub|nip-05...>`, which shows a running relay's stored NIP-05/lightning checks (status, next check, retries, last error), score and stats; `--refresh` re-checks now. ([#184](https://github.com/ohstr/ncli/pull/184))
- Adds `cache.verification` (TTL, retry backoff, per-host spacing, workers) and `cache.scoring` (profile score weights) to the relay config, and a `stats` index to `ncli relay index`. ([#184](https://github.com/ohstr/ncli/pull/184))

### Changed

- Changes the search score to count followers and zaps received, weighted by who sent them; an index rebuild now rescores from stored results and never re-fetches NIP-05 or lightning addresses. `--reverify` is removed in favour of `ncli relay verify --refresh`. ([#184](https://github.com/ohstr/ncli/pull/184))
- Deprecates the top-level `verificationWorkers` relay setting in favour of `cache.verification.workers`. ([#184](https://github.com/ohstr/ncli/pull/184))
- Builds with nmilat v0.5.0-rc.34. ([#184](https://github.com/ohstr/ncli/pull/184))

### Fixed

- Fixes relays marking working NIP-05 and lightning addresses as missing: long TLDs are checked, and a timeout, block or 5xx is retried instead of cached as "not verified" for two weeks. ([#184](https://github.com/ohstr/ncli/pull/184))
- Fixes `ncli relay index list` showing stored profile counts as the search index's entries; it now reports Meilisearch's own document count. ([#184](https://github.com/ohstr/ncli/pull/184))
- Fixes top-zapped counting invalid or self-paid zaps and duplicate receipts. ([#184](https://github.com/ohstr/ncli/pull/184))
- Fixes `ncli profile --no-verify` showing the NIP-05 address as not matching the pubkey; it now says "not checked", and `--json` sets `nip05.unchecked`. ([#184](https://github.com/ohstr/ncli/pull/184))

## [0.8.0-rc.34]

### Changed

- Builds with nmilat v0.5.0-rc.33.

## [0.8.0-rc.33]

### Changed

- The relay dashboard's time range now goes up to 24h: the relay keeps a day of 1-minute rollups (mean, max for latency quantiles) behind its hour of 2s samples. Charts start where the data does, so a relay up for a few minutes fills the chart instead of its right edge. Kiosk mode is gone; old `?kiosk` links still open. ([#181](https://github.com/ohstr/ncli/pull/181))
- Builds with nmilat v0.5.0-rc.32 and Go 1.26.10, which fixes a `crypto/x509` vulnerability (GO-2026-6809). ([#181](https://github.com/ohstr/ncli/pull/181))

## [0.8.0-rc.32]

### Changed

- Restyles the relay dashboard like a Grafana dashboard: dark and light palettes, a toolbar with time range (5m to 1h), live/paused, theme and kiosk, collapsible rows on a 24-column grid, and stat panels with sparklines and bar gauges. Charts share a crosshair, show a sorted tooltip and a Last/Max/Mean legend, open full screen or export CSV, and the view is kept in the URL. ([#178](https://github.com/ohstr/ncli/pull/178))

### Fixed

- Fixes the zaps index showing as available, with Rebuild and Drop, when `cache.topZapped.enabled` is off; it now reports why and `relay index rebuild|drop zaps` exits `usage`. Its estimate now counts zap receipts instead of every stored event, with the rebuild's scan size reported separately as `scan_estimate`. ([#180](https://github.com/ohstr/ncli/pull/180))
- Fixes `bunker history` losing requests resolved at the same moment as an event log compaction, after a restart. ([#177](https://github.com/ohstr/ncli/pull/177))

## [0.8.0-rc.31]

### Added

- Adds `logs.level` and `logs.file` to the relay config. Per-connection lines now need `debug`, and `file: false` stops writing `nrelay.log` when stderr is already kept. ([#168](https://github.com/ohstr/ncli/pull/168))

### Changed

- Writes `nrelay.log` as JSON lines, which costs less CPU per line and reads with `jq`. ([#168](https://github.com/ohstr/ncli/pull/168))
- Updates nmilat to v0.5.0-rc.31, which also escapes tags like content when computing event ids and tightens NIP-04, NIP-44, private key and NWC response checks. ([#175](https://github.com/ohstr/ncli/pull/175))

### Fixed

- Fixes relay search (NIP-50) returning profiles newest first; results now come best match first, with `limit` applied after ranking. ([#175](https://github.com/ohstr/ncli/pull/175))
- Fixes the relay's index job history (`<store>.jobs.json`) being left stale or unreadable when two jobs finished at once, losing `relay jobs list` history on restart. ([#172](https://github.com/ohstr/ncli/pull/172))
- Fixes the `apply` footer always showing Wrap/AutoScroll whatever panel is focused. It now shows the focused panel's own keys (delete, column sort, view/save event), then Restart, Save and Quit. ([#170](https://github.com/ohstr/ncli/pull/170))
- Fixes `r` in the `ping` TUI opening a Restart dialog that did nothing. ([#170](https://github.com/ohstr/ncli/pull/170))
- Fixes a `logs:` block without `filename` writing its log to a temp directory instead of `<logdir>/nrelay.log`. ([#168](https://github.com/ohstr/ncli/pull/168))

## [0.8.0-rc.30]

### Added

- Adds `nip11.banner` to the relay config, served in the NIP-11 document. ([#166](https://github.com/ohstr/ncli/pull/166))
- Adds the operator's latest notes to the relay homepage. ([#166](https://github.com/ohstr/ncli/pull/166))

### Changed

- The relay homepage hero is laid out like a Nostr profile: the banner on
  top with the icon over its edge. It uses the NIP-11 banner, or an ncli
  banner when there is none or it fails to load. ([#166](https://github.com/ohstr/ncli/pull/166))
- The dashboard, relay homepage and docs site use the ohstr favicon in place
  of the `n_` tile, which is removed. ([#166](https://github.com/ohstr/ncli/pull/166))

## [0.8.0-rc.29]

### Fixed

- Fixes `nip11.icon` in the relay config being dropped at startup, so the
  NIP-11 document had no icon unless one was set through NIP-86. ([#165](https://github.com/ohstr/ncli/pull/165))
- Fixes the relay homepage showing a broken image when the icon URL doesn't
  load; it falls back to the operator's picture, then the placeholder. ([#165](https://github.com/ohstr/ncli/pull/165))

### Changed

- The relay homepage's tab always shows the ncli favicon, no longer the
  relay's icon. ([#165](https://github.com/ohstr/ncli/pull/165))

## [0.8.0-rc.28]

### Added

- Adds the ncli logo to the relay dashboard and homepage, with a favicon on
  both. The homepage's tab switches to the relay's own NIP-11 icon once it
  loads. ([#164](https://github.com/ohstr/ncli/pull/164))

## [0.8.0-rc.27]

### Added

- Adds "remember on this browser" to the dashboard's secret-key sign-in: the
  key is saved only as a password-encrypted NIP-49 `ncryptsec` and unlocked
  with the password on the next visit. Left off, sign-in stays temporary. ([#162](https://github.com/ohstr/ncli/pull/162))
- Adds session renewal: after a key sign-in the dashboard renews its session
  while the tab stays open. ([#162](https://github.com/ohstr/ncli/pull/162))

### Fixed

- Fixes the dashboard staying on "reconnecting…" with failing panels when its
  session expired; it now returns to the sign-in screen. ([#162](https://github.com/ohstr/ncli/pull/162))

## [0.8.0-rc.26]

### Added

- Adds dashboard sign-in with a secret key, signed in the browser and never
  sent or stored, or with a NIP-46 remote signer: a `bunker://` URL or a
  `nostrconnect://` QR code for apps such as Amber and nsec.app. ([#160](https://github.com/ohstr/ncli/pull/160))
- Adds `admin.pubkeys`: personal keys that may sign in to the dashboard and
  use the admin API, so admins no longer need the relay's own key. ([#160](https://github.com/ohstr/ncli/pull/160))
- Adds a homepage at the relay's URL for browsers, built from its NIP-11, the
  operator's profile and its public groups; `homepage: false` turns it off. ([#160](https://github.com/ohstr/ncli/pull/160))

### Fixed

- Fixes browsers on any site but localhost being refused (HTTP 403) when they
  opened a WebSocket to `ncli relay`, which locked out every web client. ([#160](https://github.com/ohstr/ncli/pull/160))

## [0.8.0-rc.25]

Relay monitoring: Prometheus metrics, a one-page dashboard, and index jobs
that replace `relay stats`/`reindex`/`clear`.

### Added

- Adds an admin listener to `ncli relay` (`admin:` block, `127.0.0.1:<port+1>`
  by default) serving Prometheus metrics at `/metrics` to bearer tokens from
  `ncli relay metrics token add`. The relay refuses to start when it would be
  reachable off loopback without TLS, and collecting metrics adds no measurable
  latency. ([#154](https://github.com/ohstr/ncli/pull/154))
- Adds `ncli relay status`, `relay index list|rebuild|drop` and `relay jobs
  list|show|cancel`, which run index maintenance as jobs with progress,
  `--follow` and cancel. Rebuilds swap the new index in atomically, so search
  and top-zapped answers never go empty mid-rebuild. ([#155](https://github.com/ohstr/ncli/pull/155))
- Adds a one-page relay dashboard embedded in `ncli`: live traffic, latency,
  rejections, queues, access and process charts plus index jobs. The relay
  serves it with `admin.dashboard.enabled` (sign in with a NIP-07 extension),
  or `ncli relay dashboard` serves it locally and signs for you.
  ([#156](https://github.com/ohstr/ncli/pull/156))
- Adds `admin.hosts`: the admin listener answers only to its own address and
  these names, so a NIP-98 signature an admin made for another site can't be
  used against it. ([#158](https://github.com/ohstr/ncli/pull/158))

### Removed

- Removes `ncli relay stats`, `relay reindex` and `relay clear`, and their
  routes on the public relay port; each now names its replacement (`relay
  status`, `relay index rebuild`, `relay index drop`). ([#155](https://github.com/ohstr/ncli/pull/155))

### Fixed

- Fixes zap reindexing dropping every NIP-57 (kind 9735) receipt from the
  top-zapped index. ([#154](https://github.com/ohstr/ncli/pull/154))
- Fixes search reindexing covering only the newest `max_limit` profiles; a
  rebuild now indexes every stored profile. ([#155](https://github.com/ohstr/ncli/pull/155))

### Changed

- Updates nmilat to v0.5.0-rc.25, which reports relay activity for these
  metrics and keeps NIP-57 receipts when the zap index is rebuilt.
  ([#158](https://github.com/ohstr/ncli/pull/158))

## [0.8.0-rc.24]

### Changed

- Updates nmilat to v0.5.0-rc.24, whose NIP-CASH private transport listens for a
  reply on the relay it sent the request to; ncli's behaviour is unchanged.
  ([#152](https://github.com/ohstr/ncli/pull/152))

## [0.8.0-rc.23]

### Fixed

- Fixes huddle video freezing for good after a lost packet on `ncli relay`: a
  subscriber's keyframe requests (PLI/FIR) now reach the publisher, throttled,
  and its NACKs are answered. The SFU also asks for a keyframe once a new
  subscriber is actually receiving, and when a publisher reconnects, so the
  first picture no longer waits for the encoder's next natural keyframe. Before
  this, a 1:1 video call could lose one side's picture while audio carried on.

## [0.8.0-rc.22]

AltZap events move to kinds 9520/9521/9523.

### Changed

- Updates nmilat to v0.5.0-rc.20: AltZap events use kinds 9520/9521/9523, so
  `ncli event validate` and `ncli relay` check and index AltZap receipts under
  kind 9521. ([#150](https://github.com/ohstr/ncli/pull/150))

## [0.8.0-rc.21]

Relays hosting NIP-29 groups no longer keep a deleted subgroup in its parent.

### Fixed

- Fixes deleting a NIP-29 subgroup on `ncli relay`: it now leaves its parent's
  `child` list, so the parent's other subgroups stay readable, and an edit to
  the parent clears an id left behind by an earlier delete.
  ([#149](https://github.com/ohstr/ncli/pull/149))

## [0.8.0-rc.20]

`ncli skills install` needs `--dir`, so skills go wherever your agent reads them.

### Changed

- Makes `--dir` required for `ncli skills install`, which no longer defaults to
  `~/.claude/skills`; without it the command exits 2 and writes nothing.
  ([#141](https://github.com/ohstr/ncli/pull/141))

## [0.8.0-rc.19]

Relays configure the rest of NIP-29 group hosting from relay.yaml.

### Added

- Adds `groups.roleDescriptions`, `groups.admins`, `groups.moderationLog` and
  `groups.pendingJoins` to relay.yaml: describe roles in kind 39003, let more
  keys moderate every group, keep a moderation log, and hold codeless joins to
  closed groups for an admin.
  ([#148](https://github.com/ohstr/ncli/pull/148))
- Adds the relay's OK message to `publish --json` results (`message`), and
  `groups join` now says when a request is pending an admin.
  ([#148](https://github.com/ohstr/ncli/pull/148))

## [0.8.0-rc.18]

`ncli event` verifies, fetches and inspects any event, whoever signed it, and
relays gain NIP-86 moderation and configurable NIP-29 group roles.

### Added

- Adds `ncli event verify`, which checks any event's id and signature plus
  what it claims (author, kind, PoW, expiration, delegation, zap) and, with
  `--deleted`/`--cross-relays`, its deletion and every relay's copy. Events
  are looked up on the reference's relay hints, `--relays` or prefs, then the
  author's NIP-65 outbox, and no identity is needed.
  ([#144](https://github.com/ohstr/ncli/pull/144))
- Adds `ncli event get`, `show`, `encode`, `seen` and `rebroadcast` to print
  an event as served or as a readable card, spell it as nevent/naddr with
  relay hints, list which relays hold it, and copy it unchanged to other
  relays.
  ([#144](https://github.com/ohstr/ncli/pull/144))
- Adds `ncli event new`, `id`, `thread`, `diff`, `unwrap` and `validate` to
  build unsigned events and compute ids, walk a NIP-10/NIP-22 thread, compare
  two events, decrypt NIP-59 gift wraps, and run nmilat's per-kind rules
  before publishing.
  ([#144](https://github.com/ohstr/ncli/pull/144))
- Adds `groups.roles` to relay.yaml, which sets the moderation kinds each NIP-29
  group role may send, so a role like `moderator` has real power. Without it,
  only `admin` moderates, as before.
  ([#145](https://github.com/ohstr/ncli/pull/145))
- Adds NIP-86 moderation to `ncli relay`: ban pubkeys and events, allow or
  disallow kinds, block IPs, and change the relay's name, description and
  icon, saved across restarts. `nip86` no longer requires `membership`; the
  membership methods are added when it is on.
  ([#146](https://github.com/ohstr/ncli/pull/146))
- Adds `-e -` to `ncli id sign` and `ncli publish`, and `-o -` to `id sign`,
  so an event can be built, signed and published in one pipe.
  ([#144](https://github.com/ohstr/ncli/pull/144))

### Changed

- Updates nmilat to v0.5.0-rc.17: hosted NIP-29 groups enforce `restricted`
  and `hidden`, the relay's own key can moderate every group, and each group
  advertises its roles (kind 39003).
  ([#147](https://github.com/ohstr/ncli/pull/147))

## [0.8.0-rc.17]

`publish`, `find`, `dump` and `apply` log in to relays that require NIP-42
through a signer, so a process with no private key can use them.

### Added

- Adds NIP-42 login through a signer (`bunker+unix://`, `bunker://` or a key)
  to `publish` (`--signer`, `--auth-signer`), `find`/`dump` (`--auth-identity`,
  alias `--signer`) and `apply` (`--auth-signer`). Each connection signs one
  kind 22242 for the relay it dialed, and a failed login exits 7 with
  `reason` `login_required`, `signer_refused` or `relay_refused`.
  ([#139](https://github.com/ohstr/ncli/pull/139))

### Changed

- Names the matched rule in `ncli signer serve` denials, e.g.
  `rule "rest": denied by rule`. ([#139](https://github.com/ohstr/ncli/pull/139))

## [0.8.0-rc.16]

`ncli bunker` works on relays that require NIP-42 AUTH.

### Fixed

- Fixes `ncli bunker` hearing nothing on relays that require NIP-42 AUTH; it now
  subscribes once AUTH settles and re-subscribes when a relay closes its
  subscription. ([#137](https://github.com/ohstr/ncli/pull/137))

## [0.8.0-rc.15]

A Go 1.26.9 build with nine standard-library security fixes, and clearer
bunker refusals.

### Security

- Builds with Go 1.26.9, which fixes nine standard-library vulnerabilities in
  `net/http`, `crypto/tls` and `net/textproto`.
  ([#134](https://github.com/ohstr/ncli/pull/134))

### Changed

- Starts refusals from `ncli bunker` with `denied: ` or `invalid: `, so an
  app can tell a refusal from a malformed request.
  ([#135](https://github.com/ohstr/ncli/pull/135))

### Fixed

- Fixes `ncli bunker` history showing a quickly approved request as expired
  after a restart. ([#135](https://github.com/ohstr/ncli/pull/135))

## [0.8.0-rc.14]

A relay performance fix.

### Fixed

- Fixes `ncli relay` starving reads when many subscriptions are open; a REQ
  that can't be served within 10s now gets `CLOSED` `error: relay busy, try
  again later`. ([#133](https://github.com/ohstr/ncli/pull/133))

## [0.8.0-rc.13]

A local policy signer, and `id --save` stops printing the private key.

### Added

- Adds `ncli signer serve`, a local signer on a unix socket that signs only
  what its policy allows, with `signer status` and `signer check`; `id sign`
  and `publish` use it via `--signer bunker+unix:///path.sock`.
  ([#128](https://github.com/ohstr/ncli/pull/128))
- Adds the relay setting `pprofAddr`, which serves Go's profiler so a stuck
  relay can be inspected without stopping it.
  ([#131](https://github.com/ohstr/ncli/pull/131))

### Changed

- Stops `ncli id --save` printing the new private key; `--reveal` prints
  it. This breaks scripts that read `nsec` or `priv_hex` from its `--json`.
  ([#130](https://github.com/ohstr/ncli/pull/130))

### Fixed

- Fixes `ncli relay` leaving a valid event without an OK under heavy load;
  one queued over 10s gets `error: relay busy`, and a failing event no
  longer rejects others written with it.
  ([#132](https://github.com/ohstr/ncli/pull/132))

## [0.8.0-rc.12]

Agent skills ship inside the binary.

### Added

- Adds `ncli skills list|show|install`, so an agent with only `ncli` gets
  guidance for its version; `install` won't overwrite a changed file
  without `--force`. ([#126](https://github.com/ohstr/ncli/pull/126))

## [0.8.0-rc.11]

Import, relabel and remove vault identities.

### Added

- Adds `ncli id import`, which saves an nsec, hex key or ncryptsec to the
  vault from stdin, `--file` or a prompt, never an argument.
  ([#124](https://github.com/ohstr/ncli/pull/124))
- Adds `ncli id relabel <identifier> <new-label>`.
  ([#124](https://github.com/ohstr/ncli/pull/124))
- Adds `ncli id rm <identifier>`, which asks first and needs `--yes` with
  `--json` or no terminal. ([#124](https://github.com/ohstr/ncli/pull/124))

## [0.8.0-rc.10]

Relay examples organized by deployment scenario.

### Changed

- Moves the huddle packages under `huddle/` (`audio`, `client`, `rtp`,
  `sfu`). This breaks code that imports them.
  ([#113](https://github.com/ohstr/ncli/pull/113))
- Reorganizes `examples/relay/` by deployment scenario, from a personal relay
  to an agent swarm, replacing the feature-named files.
  ([#114](https://github.com/ohstr/ncli/pull/114))

### Fixed

- Fixes `examples/relay/full.yaml` showing `query:` at the top level, where
  it was silently ignored; it belongs under `httpBridge`.
  ([#114](https://github.com/ohstr/ncli/pull/114))

## [0.8.0-rc.9]

Security fixes from a black-box command matrix, headless bunker and space
commands, and consistent exit codes.

### Security

- Fixes `blossom upload` tokens that allowed uploading any blob; each is now
  scoped to its file's hash. ([#117](https://github.com/ohstr/ncli/pull/117))
- Fixes the relay's admin API accepting a replayed request or one without a
  body hash, which could enroll a member or mint an invite.
  ([#117](https://github.com/ohstr/ncli/pull/117))
- Accepts each NIP-98 event only once on the NIP-86 management API.
  ([#117](https://github.com/ohstr/ncli/pull/117))
- Applies REQ's private-group rules to `POST /query`.
  ([#117](https://github.com/ohstr/ncli/pull/117))
- Fixes a deleted private group's metadata and member lists staying
  readable by anyone. ([#119](https://github.com/ohstr/ncli/pull/119))

### Added

- Starts `ncli bunker` in the background without a terminal, and adds
  `bunker pending list|approve|reject` and `bunker sessions set-grant`.
  ([#119](https://github.com/ohstr/ncli/pull/119))
- Publishes the relay's NIP-43 kind:13534 member list on every join and
  leave. ([#119](https://github.com/ohstr/ncli/pull/119))
- Streams `space join` as JSON lines without a terminal, and adds
  `space chat send|list`. ([#119](https://github.com/ohstr/ncli/pull/119))

### Changed

- Moves the `id delegate` wizard to Bubble Tea v2, so commands no longer
  wait up to 5s on a terminal that doesn't answer a color query.
  ([#117](https://github.com/ohstr/ncli/pull/117))
- Changes `groups show --json` admin keys to `pubkey` and `roles`.
  ([#117](https://github.com/ohstr/ncli/pull/117))

### Fixed

- Fixes `prefs relays clear` wiping all of `prefs.yaml`, including the vault
  key. ([#117](https://github.com/ohstr/ncli/pull/117))
- Fixes `id --save` starting a new vault when the vault key is missing; it
  now refuses with `not_found`. ([#117](https://github.com/ohstr/ncli/pull/117))
- Applies a NIP-43 join to the member's open connections, and refuses an
  unauthenticated private read with `auth-required:`.
  ([#119](https://github.com/ohstr/ncli/pull/119))
- Fixes an authenticated `groups list` or `find` sometimes missing private
  groups. ([#117](https://github.com/ohstr/ncli/pull/117))
- Exits `auth` (7) when the relay refuses an anonymous `find`, `dump` or
  `groups show`, instead of printing an empty result.
  ([#117](https://github.com/ohstr/ncli/pull/117))
- Classifies a refused `groups` write by the relay's reason (`conflict`,
  `auth`, `invalid_input`) instead of `internal`, and adds the NIP-29
  `previous` tags private-group writes were missing.
  ([#117](https://github.com/ohstr/ncli/pull/117))
- Fixes exit codes across `apply`, `space`, `huddle`, `relay invites`,
  `relay reindex`, `relay context`, `miner`, `blossom`, vault labels and
  bare `ncli`, which reported success or `internal` for usage, missing-item
  and unsupported cases. ([#117](https://github.com/ohstr/ncli/pull/117), [#119](https://github.com/ohstr/ncli/pull/119))
- Makes every `--json` empty result `[]` and every `ncli relay --json` log
  line JSON. ([#117](https://github.com/ohstr/ncli/pull/117), [#119](https://github.com/ohstr/ncli/pull/119))
- Fixes `id delegate` tokens failing NIP-26 verification; re-issue older
  tokens. ([#117](https://github.com/ohstr/ncli/pull/117))
- Fixes the `ncli-huddle` skill being skipped by installers over invalid
  frontmatter. ([#117](https://github.com/ohstr/ncli/pull/117))

## [0.8.0-rc.8]

Fixes for editing private groups.

### Fixed

- Fixes `groups edit` making a private group public and rejecting edits on
  a group with subgroups; it now reads the group as the editor.
  ([#110](https://github.com/ohstr/ncli/pull/110))
- Advertises `nip29.subgroups` in `ncli relay`'s NIP-11 document.
  ([#110](https://github.com/ohstr/ncli/pull/110))

## [0.8.0-rc.7]

NIP-29 subgroups.

### Added

- Adds `groups create --parent` and `groups edit --parent` for NIP-29
  subgroups; `edit` keeps a group's existing children.
  ([#108](https://github.com/ohstr/ncli/pull/108))
- Adds `ncli groups tree`, and shows parent and children in `groups list`
  and `groups show --json`. ([#108](https://github.com/ohstr/ncli/pull/108))
- Exits 7 for `groups show` of a group that doesn't exist, the same as a
  private one you can't read. ([#108](https://github.com/ohstr/ncli/pull/108))

## [0.8.0-rc.6]

Authenticated reads, and refusals reported as refusals.

### Added

- Adds `--auth-identity` to `ncli find` and `ncli dump`, which authenticate
  (NIP-42) against a relay that requires it.
  ([#100](https://github.com/ohstr/ncli/pull/100))
- Accepts `--identity` in `groups show` and `groups list`, so a member can
  read their own private group. ([#103](https://github.com/ohstr/ncli/pull/103))
- Exits `auth` (7) from `find`, `dump`, `groups show` and `groups list` when
  the relay refuses the read, instead of reporting nothing found.
  ([#103](https://github.com/ohstr/ncli/pull/103))
- Adds `--mine` and `--member <pubkey>` to `groups list`, which list only the
  groups that pubkey belongs to. ([#104](https://github.com/ohstr/ncli/pull/104))

### Changed

- Publishes a floating `ghcr.io/ohstr/ncli:rc` image tag that tracks the
  newest release candidate. ([#98](https://github.com/ohstr/ncli/pull/98))
- Updates nmilat past v0.5.0-rc.6 for authenticated reads and the private
  group fixes. ([#100](https://github.com/ohstr/ncli/pull/100), [#104](https://github.com/ohstr/ncli/pull/104))

## [0.8.0-rc.5]

Meeting spaces and NIP-29 groups from the command line.

### Added

- Adds `ncli space create|list|show|join` for NIP-53 meeting spaces;
  `join` moves here from `ncli huddle`.
  ([#93](https://github.com/ohstr/ncli/pull/93))
- Adds `ncli groups` for NIP-29 groups, from `create` and `edit` to
  `members`, `pins` and `delete-event`; `edit` keeps every field you don't
  change. ([#94](https://github.com/ohstr/ncli/pull/94))

### Changed

- Updates nmilat to v0.5.0-rc.5, which hosts NIP-29 groups.
  ([#96](https://github.com/ohstr/ncli/pull/96))

## [0.8.0-rc.4]

Publish over HTTP.

### Added

- Adds `POST /events` to `ncli relay` behind `httpBridge.events.enabled`,
  which takes one signed event over HTTP.
  ([#91](https://github.com/ohstr/ncli/pull/91))

### Changed

- Moves the `query:` block under `httpBridge:`. This breaks configs that set
  `query:` at the top level. ([#91](https://github.com/ohstr/ncli/pull/91))
- Updates nmilat for the NIP-98 nonce fix and `POST /query` paging.
  ([#92](https://github.com/ohstr/ncli/pull/92))

## [0.8.0-rc.3]

Query over HTTP.

### Added

- Adds `POST /query` to `ncli relay` behind `query: enabled: true`, a
  NIP-98-signed HTTP alternative to a WebSocket REQ.
  ([#90](https://github.com/ohstr/ncli/pull/90))

## [0.8.0-rc.2]

Find live huddles and spaces, and chat in a call.

### Added

- Adds `ncli huddle list`, which shows a relay's live rooms with their peer
  count. ([#87](https://github.com/ohstr/ncli/pull/87))
- Adds `ncli huddle spaces`, which lists open NIP-53 spaces with a live
  session. ([#87](https://github.com/ohstr/ncli/pull/87))
- Accepts a space (naddr or coordinate) in `huddle join`, which finds its
  relay and room. ([#87](https://github.com/ohstr/ncli/pull/87))
- Adds in-call chat beside the roster when joining a space, with replies,
  quotes and backlog; `--no-chat` hides it.
  ([#87](https://github.com/ohstr/ncli/pull/87))

### Fixed

- Fixes `r` opening a "Restart?" dialog during a call.
  ([#87](https://github.com/ohstr/ncli/pull/87))

## [0.8.0-rc.1]

Relay management over HTTP, and `nostrconnect://` pairing that works with
real apps.

### Added

- Adds NIP-86, the Relay Management API, to `ncli relay` behind a `nip86:`
  block, including roles. ([#85](https://github.com/ohstr/ncli/pull/85))
- Adds `nip86.admins`, so a relay can be administered from keys other than
  its own. ([#85](https://github.com/ohstr/ncli/pull/85))
- Adds `huddle.udpPortRange`, so a relay in a container can publish the
  ports WebRTC media uses. ([#82](https://github.com/ohstr/ncli/pull/82))

### Changed

- Ends a removed member's live huddle calls.
  ([#85](https://github.com/ohstr/ncli/pull/85))
- Binds an admin request's body to its NIP-98 signature.
  ([#85](https://github.com/ohstr/ncli/pull/85))

### Fixed

- Fixes WebRTC huddles failing to connect when ICE candidates arrive before
  the SDP. ([#82](https://github.com/ohstr/ncli/pull/82))
- Fixes `ncli bunker` pairing with real apps over `nostrconnect://`, using
  every relay in the URI. ([#84](https://github.com/ohstr/ncli/pull/84))
- Applies the permissions an app requests as grants, and shows app names for
  `bunker://` pairings. ([#84](https://github.com/ohstr/ncli/pull/84))
- Answers `switch_relays` and `logout`.
  ([#84](https://github.com/ohstr/ncli/pull/84))
- Fits the "Paste nostrconnect:// URI" and "Set App Name" dialogs to their
  content. ([#84](https://github.com/ohstr/ncli/pull/84))

## [0.7.0-rc.1]

Group voice calls with video and screen share.

### Added

- Adds huddles to `ncli relay` behind a `huddle:` block: voice for NIP-53
  rooms over WebSocket, and voice, video and screen share for browsers over
  WebRTC, in the same rooms. ([#66](https://github.com/ohstr/ncli/pull/66))
- Adds `ncli huddle join <room>`, a live roster of who's present and
  speaking; it never captures a microphone.
  ([#66](https://github.com/ohstr/ncli/pull/66))
- Plays the call in `huddle join` when built with `-tags huddleaudio`; the
  default build shows "watching only". ([#76](https://github.com/ohstr/ncli/pull/76))
- Adds `huddle.requireMembership`, `huddle.iceServers` and
  `huddle.allowedOrigins`, and an example config.
  ([#66](https://github.com/ohstr/ncli/pull/66))

### Fixed

- Ends live huddles before `ncli relay` shuts down, instead of severing
  them. ([#66](https://github.com/ohstr/ncli/pull/66))

## [0.6.0]

Profiles, a network spinner, and clearer errors.

### Added

- Adds `ncli profile <identifier>`, which shows an identity's metadata,
  follows, relays, Blossom servers and lightning address from every relay.
  ([#55](https://github.com/ohstr/ncli/pull/55))
- Shows a spinner on stderr while a command waits on the network, except
  under `--json`, `-q`, `NO_COLOR` or a non-terminal.
  ([#55](https://github.com/ohstr/ncli/pull/55))
- Adds the importable packages `client/vault` and `client/prefs`, which pull
  10 modules instead of 38. ([#60](https://github.com/ohstr/ncli/pull/60))

### Changed

- Prints errors as `Error:` (red on a terminal) and help only on stderr;
  exit codes and `--json` are unchanged.
  ([#55](https://github.com/ohstr/ncli/pull/55))
- Rewrites every command's help to say what it does.
  ([#61](https://github.com/ohstr/ncli/pull/61), [#62](https://github.com/ohstr/ncli/pull/62))
- Updates nmilat to v0.4.0. ([#58](https://github.com/ohstr/ncli/pull/58))

### Fixed

- Fixes an unknown flag being reported twice and exiting 1 instead of 2.
  ([#55](https://github.com/ohstr/ncli/pull/55))
- Fixes `bunker sessions revoke-grant` without `--method` exiting as
  `internal` instead of `usage`. ([#55](https://github.com/ohstr/ncli/pull/55))
- Prints a short error and the command's help when `ncli relay` finds no
  config. ([#61](https://github.com/ohstr/ncli/pull/61))
- Fixes `ncli relay` freezing until restarted when a write had to grow its
  database file. ([#58](https://github.com/ohstr/ncli/pull/58))

## [0.5.0]

Decode cash tokens, examples in every help page, and day-scale ages.

### Added

- Reads NIP-CASH cash tokens and NIP-CW `circlehub1…` connections in
  `ncli decode`, never showing their secret.
  ([#49](https://github.com/ohstr/ncli/pull/49))
- Adds an `Example:` to every command's help.
  ([#51](https://github.com/ohstr/ncli/pull/51))

### Changed

- Defaults a local flow's `ensure` to `create`, so a missing store is
  created. ([#50](https://github.com/ohstr/ncli/pull/50))
- Shows the Age column in days and weeks (`2d4h`, `1w3d`).
  ([#53](https://github.com/ohstr/ncli/pull/53))
- Shortens help text. ([#51](https://github.com/ohstr/ncli/pull/51))
- Updates nmilat to v0.3.1. ([#53](https://github.com/ohstr/ncli/pull/53))

### Fixed

- Fixes two `Example:` commands that failed as written.
  ([#51](https://github.com/ohstr/ncli/pull/51))
- Fixes wallet transfers reusing a stale client, and NWC responses dropping
  circle fee fields, via nmilat v0.3.0.
  ([#51](https://github.com/ohstr/ncli/pull/51))

## [0.5.0-rc.1]

Decode cash tokens and examples in every help page.

### Added

- Reads NIP-CASH cash tokens and NIP-CW `circlehub1…` connections in
  `ncli decode`, never showing their secret.
  ([#49](https://github.com/ohstr/ncli/pull/49))
- Adds an `Example:` to every command's help.
  ([#51](https://github.com/ohstr/ncli/pull/51))

### Changed

- Defaults a local flow's `ensure` to `create`, so a missing store is
  created. ([#50](https://github.com/ohstr/ncli/pull/50))
- Shortens help text and uses `satoshi` as the example label.
  ([#51](https://github.com/ohstr/ncli/pull/51))
- Updates nmilat to v0.3.0. ([#51](https://github.com/ohstr/ncli/pull/51))

### Fixed

- Fixes two `Example:` commands that failed as written.
  ([#51](https://github.com/ohstr/ncli/pull/51))

## [0.4.9]

Reliable `apply stream` and `sync`.

### Fixed

- Fixes `apply stream` silently losing events while its destination
  reconnects. ([#48](https://github.com/ohstr/ncli/pull/48))
- Fixes an `apply stream` destination that could stop sending for good.
  ([#48](https://github.com/ohstr/ncli/pull/48))
- Fixes `apply sync` ignoring its `timeouts:` block.
  ([#48](https://github.com/ohstr/ncli/pull/48))

### Changed

- Renames the destination "Synced" column to "Duplicates", which is what it
  counts. ([#48](https://github.com/ohstr/ncli/pull/48))

## [0.4.8]

Paced publishing for `apply stream`.

### Fixed

- Caps unacknowledged events per remote destination with `writeConcurrency`,
  so an initial sync no longer trips a relay's rate limit.
  ([#45](https://github.com/ohstr/ncli/pull/45))
- Updates nmilat to v0.2.9, fixing stalled subscriptions and corrupted event
  JSON under load. ([#45](https://github.com/ohstr/ncli/pull/45))

## [0.4.7]

A relay fairness fix.

### Fixed

- Fixes a burst on one kind starving the other kinds in a relay's live
  subscription, via nmilat v0.2.8. ([#41](https://github.com/ohstr/ncli/pull/41))

## [0.4.6]

More NIPs on `ncli relay`, and no more dropped PoW events.

### Added

- Advertises and validates NIP-47, 48, 88, 90, AZ, B0 and B7 in
  `ncli relay`. ([#39](https://github.com/ohstr/ncli/pull/39))

### Fixed

- Fixes a destination relay dropping an event whose PoW tag overclaims its
  difficulty, via nmilat v0.2.7. ([#33](https://github.com/ohstr/ncli/pull/33))
- Advertises and validates NIP-57 and NIP-65, which `ncli relay` listed but
  never registered. ([#38](https://github.com/ohstr/ncli/pull/38))

## [0.4.5]

List relay contexts.

### Added

- Adds `ncli relay context list`. ([#31](https://github.com/ohstr/ncli/pull/31))

## [0.4.4]

Run a relay by context name.

### Added

- Adds `ncli relay -c/--context <name>`, which runs a saved context or
  creates one with a fresh identity. ([#30](https://github.com/ohstr/ncli/pull/30))

### Changed

- Lets a selected relay context win over a local `relay.yaml`.
  ([#30](https://github.com/ohstr/ncli/pull/30))

### Fixed

- Says plainly when `ncli relay` finds no config at all.
  ([#30](https://github.com/ohstr/ncli/pull/30))

## [0.4.3]

A vault error-code fix.

### Fixed

- Exits `conflict` when saving a vault identity under a taken label.
  ([#28](https://github.com/ohstr/ncli/pull/28))

## [0.4.2]

Error-code fixes from agent testing.

### Added

- Adds the `unsupported` error code (exit 8) for a server that lacks a
  capability. ([#27](https://github.com/ohstr/ncli/pull/27))

### Fixed

- Exits `usage` for wrong argument counts, without a help dump under
  `--json`. ([#27](https://github.com/ohstr/ncli/pull/27))
- Classifies a missing or wrong vault password in `id --save` as `usage` or
  `auth`. ([#27](https://github.com/ohstr/ncli/pull/27))
- Fixes `blossom mirror` failing on servers that require a hash-scoped
  token. ([#27](https://github.com/ohstr/ncli/pull/27))
- Records auto-approved requests in `bunker history`.
  ([#27](https://github.com/ohstr/ncli/pull/27))
- Fixes `ncli relay` leaking goroutines and hanging on shutdown.
  ([#27](https://github.com/ohstr/ncli/pull/27))

## [0.4.1]

TUI polish.

### Changed

- Dims unfocused panel borders, and lets Left/Right move between bunker's
  dialog buttons. ([#23](https://github.com/ohstr/ncli/pull/23))
- Shows the bunker splash screen while the board loads.
  ([#24](https://github.com/ohstr/ncli/pull/24))
- Shortens help text. ([#22](https://github.com/ohstr/ncli/pull/22))

## [0.4.0]

A Blossom client.

### Added

- Adds `ncli blossom` to upload, download, list, remove, mirror and report
  blobs, and manage servers. ([#18](https://github.com/ohstr/ncli/pull/18))

### Changed

- Draws every TUI in fixed 24-bit colors, fixing black-on-black text.
  ([#19](https://github.com/ohstr/ncli/pull/19))

## [0.3.0]

A NIP-46 remote signer.

### Added

- Adds `ncli bunker`, which signs for other apps after approval in a TUI or
  by a remembered grant, pairing over `bunker://` or `nostrconnect://`.
  ([#15](https://github.com/ohstr/ncli/pull/15))

## [0.2.0]

Sign events, and identity-based delegation.

### Added

- Adds `ncli id sign`, which signs unsigned events with a vault or nsec
  identity. ([1d9ebac](https://github.com/ohstr/ncli/commit/1d9ebac))

### Changed

- Makes `ncli ping`'s live board opt-in with `--tui`.
  ([ae902a1](https://github.com/ohstr/ncli/commit/ae902a1))
- Changes `id delegate` to take `--issuer` and `--delegatee` as any identity
  form and print the token. This breaks scripts that use `--issuer-key` or
  `--relay-key`. ([#1](https://github.com/ohstr/ncli/pull/1))

## [0.1.0]

The first public release.

### Added

- Adds `ncli relay`, a Nostr relay with NIP-11, auth, retention, search, a
  zap cache, NIP-43 membership and NIP-AA agent auth.
  ([5f6724c](https://github.com/ohstr/ncli/commit/5f6724c))
- Adds remote relay administration (`relay stats|reindex|clear|members|invites|roles`)
  and relay contexts. ([5f6724c](https://github.com/ohstr/ncli/commit/5f6724c))
- Adds `ncli apply` for stream, sync and inspect workflows, with a live TUI.
  ([5f6724c](https://github.com/ohstr/ncli/commit/5f6724c))
- Adds `ping`, `publish`, `find`, `dump`, `miner`, `id`, `prefs` and
  `version`. ([5f6724c](https://github.com/ohstr/ncli/commit/5f6724c))
- Adds structured error codes and `--json` on every command, and releases
  for Linux, macOS and Windows, Homebrew and Docker.
  ([5f6724c](https://github.com/ohstr/ncli/commit/5f6724c))
