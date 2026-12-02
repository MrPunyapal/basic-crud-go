# Laravel Go Basic CRUD

An educational counterpart of [Laravel Basic CRUD (PHP)](https://github.com/MrPunyapal/basic-crud) and [Basic CRUD (Rust)](https://github.com/MrPunyapal/basic-crud-rust), using the official [Laravel Go framework](https://laravel.com/go).

**Status: initial development.** This is not yet a runnable Laravel Go application. Generate the official starter before integrating the draft logic.

## Goals

- Posts CRUD, categories, tags, featured status, publication dates and soft deletes.
- Search, filtering, allowlisted sorting and pagination.
- Image uploads, safe URL ingestion and HTML sanitization.
- Authenticated REST API and localized responsive web UI.
- Idiomatic Go, official framework conventions, migrations, factories, seeders and comprehensive tests.

## Getting started

Follow the [official installation guide](https://laravel.com/go/docs/installation). The documented minimum is Go 1.27; use the compatible current release and Laravel CLI. Scaffold with `laravel new example-app --go` in a temporary directory and integrate the starter without replacing this repository's Git history.

Use SQLite for simple local onboarding and verify database behavior against PostgreSQL where practical. Prefer the official template system for matching the PHP application's server-rendered UI; evaluate the official Inertia starter if it better preserves the original behavior.

The isolated `draft/` directory, if present, contains preliminary framework-independent logic and a parity checklist, not an application. Do not deploy until the application has been implemented, tested and reviewed.
