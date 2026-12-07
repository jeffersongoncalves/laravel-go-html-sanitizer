![Laravel Go HTML Sanitizer](banners/laravel-go-html-sanitizer.png)

# Laravel Go HTML Sanitizer

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-html-sanitizer?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-html-sanitizer/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-html-sanitizer/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-html-sanitizer/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-html-sanitizer?style=flat-square)](LICENSE.md)

HTML sanitizer for [Laravel for Go](https://go.laravel.com), built on [bluemonday](https://github.com/microcosm-cc/bluemonday):

- safe elements only (no `<script>`, no event handlers);
- separate allowed schemes and relative-URL rules for links (`href`) and media (`src`, `poster`);
- extra allowed attributes per element;
- an input-length cap.

Go port of [jeffersongoncalves/laravel-html-sanitizer](https://github.com/jeffersongoncalves/laravel-html-sanitizer).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-html-sanitizer
```

```go
import htmlsanitizer "github.com/jeffersongoncalves/laravel-go-html-sanitizer"

laravel.Options{
	Packages: []laravel.Package{htmlsanitizer.New()},
}
```

## Configuration

| Setting | Env | Default |
|---|---|---|
| `MaxInputLength` | `HTML_SANITIZER_MAX_INPUT_LENGTH` | `2000000` characters (longer input is truncated first) |
| `AllowRelativeLinks` | — | `true` |
| `AllowRelativeMedias` | — | `true` |
| `LinkSchemes` | — | `https`, `http`, `mailto` |
| `MediaSchemes` | — | `https`, `http` |
| `Attributes` | — | `class`/`id` everywhere, `width`/`height` on `img` |

```go
htmlsanitizer.New(func(cfg *htmlsanitizer.Config) {
	cfg.AllowRelativeMedias = false
	cfg.Attributes["target"] = []string{"a"}
})
```

A protocol-relative URL (`//host/x`) never counts as relative.

## Usage

```go
safe := htmlsanitizer.From(r).Clean(userHTML)

// outside the framework
safe := htmlsanitizer.WithConfig(htmlsanitizer.DefaultConfig()).Clean(userHTML)
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
