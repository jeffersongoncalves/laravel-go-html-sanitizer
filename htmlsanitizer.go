// Package htmlsanitizer is an HTML sanitizer for Laravel for Go (bluemonday): safe elements
// only, separate allowed schemes and relative-URL rules for links and media, extra allowed
// attributes, and an input-length cap.
package htmlsanitizer

import (
	"context"
	"io"
	"slices"
	"strings"
	"sync"

	"github.com/microcosm-cc/bluemonday"
	laravel "go.laravel.com"
	"golang.org/x/net/html"
)

// Config holds the sanitizer settings (defaults match the PHP package).
type Config struct {
	// MaxInputLength truncates longer input (in characters) first; HTML_SANITIZER_MAX_INPUT_LENGTH,
	// default 2,000,000.
	MaxInputLength int
	// AllowRelativeLinks allows href="/path" and other scheme-less links. Default true.
	AllowRelativeLinks bool
	// AllowRelativeMedias allows src="/img.png" and other scheme-less media. Default true.
	AllowRelativeMedias bool
	LinkSchemes         []string // default https, http, mailto
	MediaSchemes        []string // default https, http
	// Attributes maps extra attributes to their elements (none = every element). Default
	// class/id everywhere, width/height on img.
	Attributes map[string][]string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{
		MaxInputLength:      2_000_000,
		AllowRelativeLinks:  true,
		AllowRelativeMedias: true,
		LinkSchemes:         []string{"https", "http", "mailto"},
		MediaSchemes:        []string{"https", "http"},
		Attributes:          map[string][]string{"class": nil, "id": nil, "width": {"img"}, "height": {"img"}},
	}
}

// Sanitizer cleans untrusted HTML.
type Sanitizer struct {
	configure []func(cfg *Config)
	config    Config
	once      sync.Once
	policy    *bluemonday.Policy
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Sanitizer {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Sanitizer{configure: configure, config: cfg}
}

// WithConfig returns a sanitizer with cfg as is.
func WithConfig(cfg Config) *Sanitizer { return &Sanitizer{config: cfg} }

// Register reads HTML_SANITIZER_MAX_INPUT_LENGTH.
func (s *Sanitizer) Register(app *laravel.Registrar) error {
	cfg := DefaultConfig()
	cfg.MaxInputLength = app.Env().Int("HTML_SANITIZER_MAX_INPUT_LENGTH", cfg.MaxInputLength)
	for _, c := range s.configure {
		c(&cfg)
	}
	s.config = cfg
	s.once, s.policy = sync.Once{}, nil
	app.Services(s)
	return nil
}

// From resolves the registered sanitizer.
func From(ctx context.Context) *Sanitizer { return laravel.ServicesOf[*Sanitizer](ctx) }

func (s *Sanitizer) build() *bluemonday.Policy {
	s.once.Do(func() {
		p := bluemonday.UGCPolicy()
		p.RequireNoFollowOnLinks(false)
		p.AllowRelativeURLs(true)
		p.AllowURLSchemes(append(slices.Clone(s.config.LinkSchemes), s.config.MediaSchemes...)...)
		for name, elements := range s.config.Attributes {
			if len(elements) == 0 {
				p.AllowAttrs(name).Globally()
			} else {
				p.AllowAttrs(name).OnElements(elements...)
			}
		}
		s.policy = p
	})
	return s.policy
}

// Clean sanitizes untrusted HTML.
func (s *Sanitizer) Clean(input string) string {
	if n := s.config.MaxInputLength; n > 0 && len(input) > n {
		if runes := []rune(input); len(runes) > n {
			input = string(runes[:n])
		}
	}
	return s.filterURLs(s.build().Sanitize(input))
}

// filterURLs applies the per-kind rules bluemonday can't: link schemes on href, media
// schemes on src/poster, each with its own relative-URL switch.
func (s *Sanitizer) filterURLs(clean string) string {
	var b strings.Builder
	z := html.NewTokenizer(strings.NewReader(clean))
	for {
		if z.Next() == html.ErrorToken {
			if z.Err() == io.EOF {
				return b.String()
			}
			return clean
		}
		token := z.Token()
		if token.Type == html.StartTagToken || token.Type == html.SelfClosingTagToken {
			token.Attr = slices.DeleteFunc(token.Attr, func(a html.Attribute) bool {
				switch a.Key {
				case "href":
					return !allowed(a.Val, s.config.LinkSchemes, s.config.AllowRelativeLinks)
				case "src", "poster":
					return !allowed(a.Val, s.config.MediaSchemes, s.config.AllowRelativeMedias)
				}
				return false
			})
		}
		b.WriteString(token.String())
	}
}

func allowed(value string, schemes []string, relative bool) bool {
	value = strings.TrimSpace(value)
	if scheme, ok := scheme(value); ok {
		return slices.ContainsFunc(schemes, func(s string) bool { return strings.EqualFold(s, scheme) })
	}
	return relative && !strings.HasPrefix(value, "//")
}

// scheme returns the URL scheme, if value has one (https in https://x, mailto in mailto:a@b).
func scheme(value string) (string, bool) {
	end := strings.IndexAny(value, ":/?#")
	if end <= 0 || value[end] != ':' {
		return "", false
	}
	return value[:end], true
}
