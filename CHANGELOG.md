<!--
Guiding Principles:

Changelogs are for humans, not machines.
There should be an entry for every single version.
The same types of changes should be grouped.
Versions and sections should be linkable.
The latest version comes first.
The release date of each version is displayed.
Mention whether you follow Semantic Versioning.

Usage:

Change log entries are to be added to the Unreleased section under the
appropriate stanza (see below). Each entry is required to include a tag and
the Github issue reference in the following format:

* (<tag>) \#<issue-number> message

Types of changes (Stanzas):

"Features" for new features.
"Improvements" for changes in existing functionality.
"Deprecated" for soon-to-be removed features.
"Bug Fixes" for any bug fixes.
"API Breaking" for breaking API function signatures.
Ref: https://keepachangelog.com/en/1.0.0/
-->

# Changelog

## Unreleased

## [v3.3.0](https://github.com/JulianToledano/goingecko/releases/tag/v3.3.0) - 2026-12-25

### API Breaking

* [61](https://github.com/JulianToledano/goingecko/pull/61) `ContractAddressInfo.StatusUpdates` is now a `[]types.StatusUpdate` instead of a `[]string`, which failed to decode.
* [61](https://github.com/JulianToledano/goingecko/pull/61) `CoinInfo` can no longer be compared with `==`, as it has the new `Platforms` map.
* [67](https://github.com/JulianToledano/goingecko/pull/67) The minimum Go version is now 1.26, the oldest one supported by the Go team.

### Features

* [58](https://github.com/JulianToledano/goingecko/pull/58) Add the onchain DEX API (GeckoTerminal) endpoints: onchain prices, search and id map, pools, new and trending pools, tokens, OHLCV charts, trades and liquidity events, wallets, holders and categories.
* [64](https://github.com/JulianToledano/goingecko/pull/64) Add the `/key` endpoint, `Key`, with the plan, rate limits and credit usage of the account.
* [66](https://github.com/JulianToledano/goingecko/pull/66) Add `Has` to `Market`, `MarketData` and `PriceRates`, to tell the values that the API returns as `null` apart from an actual zero.

### Bug Fixes

* [66](https://github.com/JulianToledano/goingecko/pull/66) `SimplePrice` and `SimpleTokenPrice` leave out the values that the API returns as `null`, instead of returning them as `0`.
* [64](https://github.com/JulianToledano/goingecko/pull/64) The websocket client no longer includes the API key in the errors returned by `Connect`. It now sends the key in a header by default, use `websocket.WithAuthMode(websocket.AuthModeQuery)` to send it in the URL as before.
* [64](https://github.com/JulianToledano/goingecko/pull/64) The API key is no longer sent to other hosts when a request or a websocket handshake is redirected.
* [62](https://github.com/JulianToledano/goingecko/pull/62) `CoinsIdMarketChart` no longer sends `interval=daily` by default, so the API picks the granularity from `days`. Use `coins.WithIntervalIdMarketChart("daily")` to keep daily data.
* [62](https://github.com/JulianToledano/goingecko/pull/62) Escape ids, addresses and other values used in request paths. Callers that already escape them must stop doing so. Empty values, `.` and `..` now return `api.ErrInvalidPathParam` without sending a request.
* [62](https://github.com/JulianToledano/goingecko/pull/62) `GeckoApiVersion` returns the version of the latest release.
* [61](https://github.com/JulianToledano/goingecko/pull/61) Add the response fields missing from our types, among them coin `platforms`, `ico_data` and `status_updates`, the 1 year price change of markets, the depth of tickers, and the categories, NFTs and RWAs of search and trending.
* [61](https://github.com/JulianToledano/goingecko/pull/61) Fix `ContractInfo` failing for coins with status updates.
* [61](https://github.com/JulianToledano/goingecko/pull/61) Fix fields that were always empty because of a wrong name: use `IndexBasisPercentage` and `LastTraded` in derivatives tickers, and `Zhtw` in `Localization`. `IndexBasicPercentage`, `LastTradedAt` and `Zhw` are deprecated. `IcoData.Links` is now decoded.
* [61](https://github.com/JulianToledano/goingecko/pull/61) Send the `status` param set with `exchanges.WithStatus` in `ExchangesList`, it was ignored.
* [59](https://github.com/JulianToledano/goingecko/pull/59) Send slice values passed to `WithURLParams` (such as `ids`, `coin_ids` or `price_change_percentage`) as comma-separated lists instead of Go's `[a b]` format.
* [60](https://github.com/JulianToledano/goingecko/pull/60) Fix the retry delay of `NewDefaultRateLimitedClient` and `NewDemoApiRateLimitedClient`, which was 2 nanoseconds instead of 2 seconds.
* [60](https://github.com/JulianToledano/goingecko/pull/60) `NewDefaultClient` and `NewDefaultRateLimitedClient` now use an HTTP client with a 30 second timeout instead of `http.DefaultClient`, which has none.
* [60](https://github.com/JulianToledano/goingecko/pull/60) `RateLimitedClient` no longer panics or stops sending requests when configured with a non-positive rate limit, a nil rate limiter or negative retries.

### Improvements

* [65](https://github.com/JulianToledano/goingecko/pull/65) Export the option types of every endpoint, such as `coins.MarketsOption`, and `http.Option`, so that lists of options can be declared and built conditionally.
* [65](https://github.com/JulianToledano/goingecko/pull/65) Endpoints that return a pointer now return `api.ErrNullResponse` when the API answers with `null`, instead of a nil pointer without an error.
* [63](https://github.com/JulianToledano/goingecko/pull/63) `RateLimitedClient` also retries 502, 503 and 504 responses and dropped connections, and adds up to 25% of random jitter to the retry delay.
* [63](https://github.com/JulianToledano/goingecko/pull/63) `APIError.Error()` includes the reason given by the API.
* [60](https://github.com/JulianToledano/goingecko/pull/60) `RateLimitedClient` respects the `Retry-After` header and holds back all its requests after a 429 response. `APIError` exposes the header as `RetryAfter`.

## [v3.2.0](https://github.com/JulianToledano/goingecko/releases/tag/v3.2.0) - 2026-07-04

### Features

* [53](https://github.com/JulianToledano/goingecko/pull/53) Add implementation for coingecko [websockets api](https://docs.coingecko.com/websocket)
* [54](https://github.com/JulianToledano/goingecko/pull/54) Add coins paid endpoints
* [55](https://github.com/JulianToledano/goingecko/pull/55) Add enterprise and analyst endpoints
* [56](https://github.com/JulianToledano/goingecko/pull/56) Add public treasury endpoints

### Improvements

* [57](https://github.com/JulianToledano/goingecko/pull/57) Add common dict options for all endpoints

## [v3.1.0](https://github.com/JulianToledano/goingecko/releases/tag/v3.1.0) - 2025-11-28

### Features

* [47](https://github.com/JulianToledano/goingecko/pull/47) Adds a rate limited client with configurable request limits and exponential backoff retry policy.

## Bug Fixes

* [50](https://github.com/JulianToledano/goingecko/pull/50) Fix typo on markets `Market.MarketCapRank` field.

## [v3.0.3](https://github.com/JulianToledano/goingecko/releases/tag/v3.0.3) - 2025-04-18

### Improvements

* [#44](https://github.com/JulianToledano/goingecko/pull/44) Return API errors.

## [v3.0.2](https://github.com/JulianToledano/goingecko/releases/tag/v3.0.2) - 2025-03-01

### Bug Fixes

* [#42](https://github.com/JulianToledano/goingecko/pull/42) Update `categories` endpoint.

## [v3.0.1](https://github.com/JulianToledano/goingecko/releases/tag/v3.0.1) - 2025-02-07

### Bug Fixes

* [#39](https://github.com/JulianToledano/goingecko/pull/39) Change CodeStats types from int16 to int64.
* [#41](https://github.com/JulianToledano/goingecko/pull/41) Use int64 and float64 in all types.

## [v3.0.0](https://github.com/JulianToledano/goingecko/releases/tag/v3.0.0) - 2025.01-25

### Improvements

* [#31](https://github.com/JulianToledano/goingecko/pull/31) [32](https://github.com/JulianToledano/goingecko/pull/32) Updated api functions signature to use options for optional api arguments.
* [#33](https://github.com/JulianToledano/goingecko/pull/33) Update module path to v3.

### API Breaking

* [#31](https://github.com/JulianToledano/goingecko/pull/31) [32](https://github.com/JulianToledano/goingecko/pull/32) Updated api functions signature to use options for optional api arguments.
