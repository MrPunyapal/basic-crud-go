# Laravel Go framework notes

Reviewed against the official starter and `go.laravel.com` v0.1.0 source on 2026-12-03. This file records observations, not upstream bug reports. No issues or pull requests were opened.

## Verified integration choices

- The selected framework release requires Go 1.27. Use the current supported toolchain listed in the official installation guide.
- The framework provides request validation, sessions, views, routing, model queries, migrations and authentication middleware. The app uses these APIs directly.
- The framework's authentication middleware accepts an app-supplied resolver (`auth.Via`). The starter does not provide Laravel Sanctum-style personal access tokens, so this app stores a SHA-256 digest and resolves bearer tokens in a small app handler.
- No translation catalog or locale negotiation package was found in the framework source. The app uses embedded JSON catalogs and a same-origin locale cookie for English, French, Arabic, Hindi and Gujarati.

These are framework coverage gaps for this application's needs, not defects in Laravel Go. They are kept local to the application and can be replaced if the framework adds supported equivalents.

## Reproduction and evidence

The installed framework version is selected in `go.mod`. Inspect the public APIs in the pinned module or the upstream source. The auth integration is visible in `routes/routes.go` and `handlers/posts/posts.go`; locale handling is in `resources/locales/` and the locale-switch handler.

Recheck these notes when upgrading Laravel Go. The beta framework may add or change APIs between releases.
