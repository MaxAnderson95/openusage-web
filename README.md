# openusage-web

A mobile-first web dashboard for the [OpenUsage](https://github.com/robinebers/openusage)
macOS menu-bar app. It proxies OpenUsage's loopback-only API and presents subscription limits,
reset times, spending data, and usage trends as an installable PWA.

This is an unofficial companion project and is not affiliated with or maintained by OpenUsage.

## Features

- Responsive light and dark interfaces designed for phones
- Remaining-limit fuel gauges with live reset countdowns
- Provider spending, status notes, rate-limit messages, and usage charts
- Automatic cached-data refresh every 60 seconds and pull-to-refresh
- Confirmed force refresh that asks OpenUsage to poll providers immediately
- Installable PWA with automatic UI reloads after server updates
- Single Go binary with embedded static assets and no third-party dependencies

## Requirements

- macOS with [OpenUsage](https://github.com/robinebers/openusage) installed and running
- Go 1.25 or newer when building from source
- HTTPS when installing the dashboard as a PWA on another device

OpenUsage must expose its local API on the default `127.0.0.1:6736` address. Forced provider
refreshes use the helper installed at `/Applications/OpenUsage.app/Contents/Helpers/openusage`.
Both locations can be overridden with command-line flags.

## Build And Run

```sh
./build.sh
./bin/openusage-web
```

The server listens on `127.0.0.1:6737` by default. Open http://127.0.0.1:6737 in a browser on the
same Mac, or place an authenticated/private HTTPS reverse proxy in front of it for remote access.

Available flags:

```text
-addr string
      listen address (default "127.0.0.1:6737")
-openusage-cli string
      OpenUsage CLI path (default "/Applications/OpenUsage.app/Contents/Helpers/openusage")
-upstream string
      OpenUsage API base URL (default "http://127.0.0.1:6736")
```

Set `GO` to select a specific Go executable when running `build.sh`:

```sh
GO=/path/to/go ./build.sh
```

## Refresh Behavior

The browser's 60-second interval and pull-to-refresh read OpenUsage's existing cache through
`GET /api/usage`. They do not contact providers directly.

The header refresh button asks for confirmation before sending `POST /api/refresh`. The server then
runs `openusage --force`, permits only one forced refresh at a time, and enforces a 90-second timeout.
After it finishes, the browser reads the updated cache.

## Security

The server binds to loopback by default and provides no user authentication. Keep it on loopback and
expose it only through a trusted private proxy or network with its own access controls.

The force-refresh endpoint requires a custom same-app request header. This makes the browser perform
a CORS preflight for cross-origin attempts, preventing unrelated websites from triggering provider
polls. This is CSRF protection, not authentication.

The dashboard displays usage and spending information returned by OpenUsage. Treat access to it as
sensitive even though it does not expose provider credentials.

## API

- `GET /api/usage` proxies OpenUsage's `GET /v1/usage` response.
- `POST /api/refresh` triggers `openusage --force` and requires
  `X-OpenUsage-Web: force-refresh`.

## License

[MIT](LICENSE)
