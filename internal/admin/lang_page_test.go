package admin

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var cjkRE = regexp.MustCompile(`[\x{3000}-\x{303f}\x{3400}-\x{4dbf}\x{4e00}-\x{9fff}\x{f900}-\x{faff}\x{ff00}-\x{ffef}]`)
var simplifiedRE = regexp.MustCompile(`[\x{9875}\x{8bbe}\x{5f00}\x{8fd9}\x{65f6}\x{540e}\x{53d1}\x{7ecf}\x{8bf4}\x{5bf9}\x{95ee}\x{9898}\x{8fd8}\x{95e8}\x{8f66}\x{957f}\x{89c1}\x{8fb9}\x{53d8}\x{5355}\x{663e}\x{7ebf}\x{7f51}\x{5173}\x{9009}\x{7f16}\x{8bfb}\x{5e93}\x{8ba4}\x{8bc1}\x{6743}\x{5f55}\x{5ba1}\x{7b7e}\x{56fe}\x{9c7c}\x{635e}\x{6302}\x{7f57}\x{8f6f}\x{952e}\x{76d8}\x{52a1}\x{5458}\x{5e94}\x{6001}\x{8bd5}\x{9a8c}\x{68c0}\x{4f20}\x{7f13}\x{51b2}\x{8282}\x{7eaa}\x{5f55}\x{8f93}]+`)

func TestLangFromRequestPrecedence(t *testing.T) {
	cases := []struct {
		name          string
		target        string
		cookie        string
		accept        string
		wantLang      string
		wantFromQuery bool
	}{
		{"query de overrides cookie zh", "/?lang=de", "zh", "", "de", true},
		{"query en overrides cookie zh", "/?lang=en", "zh", "", "en", true},
		{"query zh overrides cookie en", "/?lang=zh", "en", "", "zh", true},
		{"query ru overrides cookie en", "/?lang=ru", "en", "", "ru", true},
		{"invalid query falls back to cookie", "/?lang=xx", "en", "", "en", false},
		{"cookie de", "/", "de", "", "de", false},
		{"cookie en", "/", "en", "", "en", false},
		{"cookie ru", "/", "ru", "", "ru", false},
		{"invalid cookie ignored", "/", "xx", "", "zh", false},
		{"Accept-Language de", "/", "", "de-DE,de;q=0.9,en;q=0.8", "de", false},
		{"Accept-Language en", "/", "", "en-US,en;q=0.9,zh-CN;q=0.8", "en", false},
		{"Accept-Language zh", "/", "", "zh-CN,zh;q=0.9,en;q=0.8", "zh", false},
		{"Accept-Language ru", "/", "", "ru-RU,ru;q=0.9,en;q=0.8", "ru", false},
		{"Accept-Language skips unknown to ru", "/", "", "es-ES,xx;q=0.9,ru;q=0.5", "ru", false},
		{"query ja overrides cookie en", "/?lang=ja", "en", "", "ja", true},
		{"cookie ja", "/", "ja", "", "ja", false},
		{"Accept-Language ja", "/", "", "ja-JP,ja;q=0.9,en;q=0.8", "ja", false},
		{"query fr overrides cookie en", "/?lang=fr", "en", "", "fr", true},
		{"cookie fr", "/", "fr", "", "fr", false},
		{"Accept-Language fr", "/", "", "fr-FR,fr;q=0.9,en;q=0.8", "fr", false},
		{"query pt overrides cookie en", "/?lang=pt", "en", "", "pt", true},
		{"cookie pt", "/", "pt", "", "pt", false},
		{"Accept-Language pt", "/", "", "pt-BR,pt;q=0.9,en;q=0.8", "pt", false},
		{"Accept-Language order beats weight", "/", "", "en-US;q=0.4,ru;q=0.9", "en", false},
		{"unknown falls back to default", "/", "", "es-ES,xx;q=0.8", "zh", false},
		{"empty falls back to default", "/", "", "", "zh", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, c.target, nil)
			if c.cookie != "" {
				r.AddCookie(&http.Cookie{Name: "lang", Value: c.cookie})
			}
			if c.accept != "" {
				r.Header.Set("Accept-Language", c.accept)
			}
			lang, fromQuery := langFromRequest(r)
			if lang != c.wantLang || fromQuery != c.wantFromQuery {
				t.Fatalf("lang=%q fromQuery=%v, want %q %v", lang, fromQuery, c.wantLang, c.wantFromQuery)
			}
		})
	}
}

func TestLangSpecsCoverSupportedLanguages(t *testing.T) {
	want := []string{"zh", "de", "en", "ru", "ja", "fr", "pt"}
	got := langCodes()
	if len(got) != len(want) {
		t.Fatalf("langCodes=%v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("langCodes=%v, want %v", got, want)
		}
	}
	for _, code := range got {
		s := langByCode(code)
		if s == nil {
			t.Fatalf("langByCode(%q) is nil", code)
		}
		if s.htmlLang == "" || s.title == "" || s.native == "" || s.aria == "" || len(s.accept) == 0 {
			t.Fatalf("incomplete langSpec for %q: %+v", code, *s)
		}
		if code != "zh" && (code != "ja" && cjkRE.MatchString(s.title+s.aria+s.native) ||
			code == "ja" && simplifiedRE.MatchString(s.title+s.aria+s.native)) {
			t.Fatalf("CJK leaked in %q spec: title=%q aria=%q native=%q",
				code, s.title, s.aria, s.native)
		}
	}
}

func readIndexHTML(t *testing.T) []byte {
	t.Helper()
	raw, err := fs.ReadFile(WebFS(), "index.html")
	if err != nil {
		t.Fatalf("read embedded index.html: %v", err)
	}
	return raw
}

func TestRenderIndexGermanWithoutLanguageSwitcher(t *testing.T) {
	raw := readIndexHTML(t)
	de := string(renderIndex(raw, "de"))
	for _, want := range []string{
		`<html lang="de">`,
		`<title>RF4 Admin-Konsole</title>`,
		`window.__LANG__="de";`,
		`window.__ENTITY_NAMES__=`,
		`"Flussbarsch"`,
	} {
		if !strings.Contains(de, want) {
			t.Fatalf("de page shell missing %q", want)
		}
	}
	for _, forbidden := range []string{
		`id="lang-switch"`,
		`class="lang-switch"`,
		`?lang=`,
		`function box()`,
	} {
		if strings.Contains(de, forbidden) {
			t.Fatalf("language switcher element %q must not be rendered", forbidden)
		}
	}
	title := strings.SplitN(strings.SplitN(de, "<title>", 2)[1], "</title>", 2)[0]
	if cjkRE.MatchString(title) {
		t.Fatalf("de page title contains CJK: %q", title)
	}
}

func TestRenderIndexUnknownLangFallsBackToGerman(t *testing.T) {
	raw := readIndexHTML(t)
	got := string(renderIndex(raw, "xx"))
	if !strings.Contains(got, `window.__LANG__="de";`) {
		t.Fatalf("unknown lang must fall back to de")
	}
	if strings.Contains(got, `window.__LANG__="xx";`) {
		t.Fatal("unknown lang code leaked into window.__LANG__")
	}
}

func TestRenderIndexWithoutMarkersReturnsRaw(t *testing.T) {
	raw := []byte("<p>no markers here</p>")
	if got := string(renderIndex(raw, "de")); got != string(raw) {
		t.Fatalf("raw page modified: %q", got)
	}
}

func TestHandleIndexPageLockedToGermanWithoutSwitcher(t *testing.T) {
	s := &Server{webFS: WebFS()}
	for _, tc := range []struct {
		target string
		accept string
	}{
		{"/", ""},
		{"/?lang=en", "en-US,en;q=0.9"},
		{"/?lang=zh", "zh-CN,zh;q=0.9"},
		{"/index.html?lang=ru", "ru-RU,ru;q=0.9"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.target, nil)
		if tc.accept != "" {
			req.Header.Set("Accept-Language", tc.accept)
		}
		s.handleIndexPage(rec, req)
		res := rec.Result()
		for _, c := range res.Cookies() {
			if c.Name == "lang" {
				t.Fatalf("%s unexpectedly set lang cookie: %+v", tc.target, c)
			}
		}
		body := rec.Body.String()
		if !strings.Contains(body, `window.__LANG__="de";`) || !strings.Contains(body, `<html lang="de">`) {
			t.Fatalf("%s did not serve locked German shell", tc.target)
		}
		if strings.Contains(body, `id="lang-switch"`) {
			t.Fatalf("%s must not render language switcher", tc.target)
		}
	}
}
