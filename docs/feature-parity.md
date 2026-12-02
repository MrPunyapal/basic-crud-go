# Feature parity checklist

Reference: https://github.com/MrPunyapal/basic-crud — inspect the latest main before implementation.

Only the preliminary standalone filter parser is implemented. All application-level items below remain pending.

- [ ] Official Laravel Go scaffold and reproducible setup
- [ ] Posts and categories models, relation, migrations, factories and seeds
- [ ] Web CRUD, featured toggle and soft deletes
- [ ] Search, published filter, sort allowlist and pagination (10 per page)
- [ ] Unique ASCII slug, title length, category existence, tags, dates and file validation
- [ ] File uploads, image preview and replacement, safe remote URL import
- [ ] HTML sanitization, CSRF, database constraints and secure upload handling
- [ ] Authenticated REST resource routes and original JSON contracts
- [ ] Original responsive UI, rich text editing, localized feedback and preserved query strings
- [ ] English, French, Arabic (RTL), Hindi and Gujarati
- [ ] Unit, HTTP, database, security and browser tests
- [ ] Windows, Linux and macOS CI and setup documentation

Use the official Laravel Go docs (https://laravel.com/go/docs/installation) for implementation. Verify the installed framework APIs and record confirmed framework limitations with reproductions. Do not assume that PHP or Rust APIs exist in Go.
