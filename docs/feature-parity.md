# PHP feature parity

Reference: [MrPunyapal/basic-crud](https://github.com/MrPunyapal/basic-crud), inspected from the local reference checkout. This table records the Go implementation and how it was checked.

| PHP feature | Laravel Go implementation | Status and evidence |
| --- | --- | --- |
| Post list, create, show, edit, update, and soft delete | `routing.Router.Resource` and `handlers/posts` | Implemented; Playwright CRUD workflow and API soft-delete feature test |
| Categories and post relationship | `models.Category`, `models.Post`, `belongs_to` relation | Implemented; seeded list/detail and request validation check category IDs |
| Tags, featured state, publication date, image, and timestamps | Typed `models.Post` fields with nullable Go values | Implemented; browser create/edit checks tags, image replacement, and featured toggle |
| Search by title and published-only filter | Shared `parseFilters`; published means publication time is now or earlier | Implemented; browser checks query-filter navigation |
| Allowlisted title, featured, and creation-date sorting | `sortURL` plus query-builder order clauses and stable ID tiebreak | Implemented; browser checks title order and direction cycle |
| Ten-item pagination with preserved filters | Laravel Go paginator with `WithQueryString` | Implemented; browser checks page 2 and retained sort/search values |
| Validation: required fields, title/slug length, ASCII slug, unique slug, active category, tags, and publication date | `postInput.Rules`, DB constraints, and `web.InputError` | Implemented; browser checks invalid form, API test checks 422, schema backs unique-slug constraint |
| Required image on create; optional image on update | Multipart upload or remote URL, replacement stored before model save, rollback cleanup | Implemented; browser checks upload, preview, replacement, and preservation |
| Remote image URL import | Bounded HTTP client, redirect checks, public DNS/IP validation and pinned dialing | Implemented; URL, redirect, mixed DNS, pixel, byte-size, decode, and sanitizer tests in `uploads` |
| Sanitized rich-text editor | Trix input, `bluemonday` sanitizer, escaped Go HTML templates | Implemented; browser checks rich-text submit; sanitizer tests check unsafe markup |
| Authenticated REST resource | `/api/posts` handlers protected with `auth.Via`; random bearer tokens stored as SHA-256 digests | Implemented; tests cover 401, pagination JSON, 422, and 204 soft-delete; local multipart create/update smoke checks passed |
| API JSON contract | `data`, `links`, and `meta` pagination envelope; numeric featured flag; standard CRUD statuses | Implemented; API feature tests and local create/update/delete requests |
| English, French, Arabic, Hindi, and Gujarati | Embedded JSON labels and locale cookie; Arabic sets `dir="rtl"` | Implemented; browser verifies French and Arabic persistence/RTL; catalogs include all five locales |
| Responsive and accessible web UI | Embedded `html/template` views, local fonts, Trix, Tom Select, keyboard-visible controls | Implemented; Playwright desktop/mobile workflows and screenshots |
| CSRF, upload validation, stored XSS, SQL injection, and path access | Framework CSRF, validated image decode, sanitized content, bound query parameters, managed image keys | Implemented; browser and focused upload tests; image delivery checks active post ownership |
| Factories, migrations, and seeders | `database/factories`, `database/migrations`, `database/seeders` | Implemented; SQLite fresh migrations and both seeders run successfully |
| Windows, Linux, and macOS checks | `.github/workflows/ci.yml` matrix; Linux race test and PostgreSQL migration/seed job | Configured; GitHub Actions results require a push to run |

## Verified locally

- SQLite fresh migrations, base seeding, and demo seeding.
- Laravel Go route table, including the authenticated `/api/posts` resource.
- Browser CRUD, invalid form feedback, upload preview/replacement, tags, featured toggle, delete, search, sorting, pagination, and locale switching.
- Desktop and mobile browser captures; the optional PHP reference screenshot run completed against the isolated PHP reference checkout.
- API bearer authentication, paginated response, invalid-input 422, multipart create, update preserving the image, and 204 delete.
- Go feature, filter, and upload unit tests.

## Remaining environment-dependent checks

- Race detection is configured on the Linux CI runner. The local Windows environment has CGO disabled and no C compiler.
- The PostgreSQL job runs migrations and seeders against PostgreSQL 16 in GitHub Actions; a local PostgreSQL server is not installed in this workspace.
- The PHP browser comparison captures matching screens but does not run a pixel-diff threshold. The screenshot pair is included for review.
