![Laravel Go Tawk To](banners/laravel-go-tawk-to.png)

# Laravel Go Tawk To

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-tawk-to?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-tawk-to/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-tawk-to/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-tawk-to/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-tawk-to?style=flat-square)](LICENSE.md)

[Tawk.to live chat](https://www.tawk.to) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-tawk-to](https://github.com/jeffersongoncalves/laravel-tawk-to). The settings live in the same `settings` rows (group `tawk_to`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-tawk-to
```

Install the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import tawkto "github.com/jeffersongoncalves/laravel-go-tawk-to"

s := settings.Defaults[tawkto.Settings]()
id := "0123456789abcdef01234567"
s.PropertyID, s.IdentifyUsers = &id, true
err := settings.Save(ctx, s)

// in your layout's handler, with the signed-in user (or nil)
chat, err := tawkto.Render(r, &tawkto.Visitor{Name: user.Name, Email: user.Email})
if err != nil {
	return web.Fail(err)
}
return web.View("home", map[string]any{"TawkTo": chat}) // template.HTML, put it before </body>
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`). `tawkto.Script(s, visitor, nonce)` renders from given settings.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `property_id` | `nil` | Tawk.to property ID (24 hex chars). Anything else renders nothing. |
| `widget_id` | `default` | Widget ID from the embed code (alphanumeric). |
| `identify_users` | `false` | Send the visitor you pass to `Render` (name, email) to the chat. Needs an email. |
| `only_when_open` | `false` | Used by the PHP app with laravel-open-hours. Not ported: the Go module always renders. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` returns an `error` when the settings can't be read (the PHP package would fail the page the same way).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
