## [v1.1.1] - 2026-12-29

### Added

- Click to load on shared videos: Beeper downloads the video and plays it in the chat (`c3b0652`)
- Shared videos and photo posts show their cover image above the caption (`f1a9f4d`)
- Optional proxy for the whole bridge or per login (`a0a9a68`)
- Supervisor script for running the bridge on an Android TV box, `deploy/tiktok.sh` (`24b2e18`)

### Changed

- Shared posts are linked instead of downloaded as they arrive; private videos are still uploaded (`781c4ea`)
- The caption is the link to the post, with hashtags removed; without a caption it reads "Video" or "Photo" (`f1a9f4d`, `24b2e18`, `60b8335`)
- Post links no longer need the poster's handle, so no profile lookup is made (`781c4ea`)
- A first login backfills up to 50 pages per chat, pausing between pages (`a0f7020`)
- The TikTok web page is cached instead of reloaded before every action (`a0f7020`)
- The bridge has a TikTok network icon (`a1512e2`)
- Upgraded mautrix to v0.34.0; building now needs Go 1.27 (`c3b0652`)

### Fixed

- Private media downloads no longer send the session cookie to non-TikTok hosts (`096d248`)
- Session values that TikTok rotates are now used everywhere and saved (`096d248`, `8832ca0`)
- Requests and downloads have timeouts, size limits and connection caps (`096d248`)
- Dropped websockets reconnect with a back-off, and rate limits pause the whole account (`a0f7020`, `8832ca0`)
- Accounts outside TikTok's Singapore region receive messages (`091966a`)
- `network:` config settings are no longer reset to defaults on every start (`53852a6`)
- `cmd/libtiktok-test` builds again (`e857aa5`)
