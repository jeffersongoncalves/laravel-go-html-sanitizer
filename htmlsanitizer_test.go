package htmlsanitizer_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	hs "github.com/jeffersongoncalves/laravel-go-html-sanitizer"
)

func TestStripsScriptsAndHandlersKeepsSafeMarkup(t *testing.T) {
	html := hs.New().Clean(`<p class="lead" id="x" onclick="evil()">Hi <script>alert(1)</script><b>there</b> &amp; you</p>`)
	for _, want := range []string{`class="lead"`, `id="x"`, `<b>there</b>`, `&amp; you`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
	if strings.Contains(html, "onclick") || strings.Contains(html, "<script") {
		t.Errorf("unsafe: %s", html)
	}
}

func TestLinkAndMediaSchemesAreSeparate(t *testing.T) {
	html := hs.New().Clean(`<a href="mailto:a@b.c">m</a><a href="javascript:alert(1)">j</a><a href="/docs">r</a><img src="mailto:x" width="10"><img src="/a.png">`)
	for _, want := range []string{`href="mailto:a@b.c"`, `href="/docs"`, `width="10"`, `src="/a.png"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
	if strings.Contains(html, "javascript:") || strings.Contains(html, `src="mailto:x"`) {
		t.Errorf("unsafe: %s", html)
	}

	strict := hs.New(func(cfg *hs.Config) { cfg.AllowRelativeLinks, cfg.AllowRelativeMedias = false, false })
	html = strict.Clean(`<a href="/docs">r</a><img src="/a.png"><img src="https://x/a.png"><a href="//evil.test">p</a>`)
	if strings.Contains(html, "/docs") || strings.Contains(html, `src="/a.png"`) || strings.Contains(html, "evil.test") {
		t.Errorf("relative kept: %s", html)
	}
	if !strings.Contains(html, `src="https://x/a.png"`) {
		t.Errorf("absolute dropped: %s", html)
	}
}

func TestTruncatesLongInputAndReadsEnv(t *testing.T) {
	if got := hs.New(func(cfg *hs.Config) { cfg.MaxInputLength = 5 }).Clean("abcdéfgh"); got != "abcd&eacute;" && got != "abcdé" {
		t.Errorf("truncated = %q", got)
	}
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{hs.New()}},
		laraveltest.Env(map[string]string{"HTML_SANITIZER_MAX_INPUT_LENGTH": "3"}))
	if got := hs.From(client.Context()).Clean("abcdef"); got != "abc" {
		t.Errorf("env cap = %q", got)
	}
}
