package admin

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
)

// 语言口径（i18n）：?lang= 参数 > cookie lang > Accept-Language > 默认 zh。
// cookie 名 lang，取值见 langSpecs，Path=/，Max-Age=31536000（一年）。
// 只影响页面壳（<html lang>、window.__LANG__、语言切换控件）；文案本身在前端字典里。
//
// 语言是一张表而不是 if/else：加一门语言只改 langSpecs + 前端字典，
// 判定、协商、控件、页面壳四处同时生效，不会有「加了 ru 但某处仍当二元语言」的漏网。

const langCookieMaxAge = 31536000 // 一年，按简报标准 7 的口径

// defaultLang is the internal source language for legacy API fields.
const defaultLang = "zh"

// webUILang locks the served web admin UI to German without a language switcher.
const webUILang = "de"

// langSpec 是一门受支持语言在「页面壳」上的全部可见差异。
type langSpec struct {
	code     string // 写进 cookie 与 window.__LANG__ 的值
	htmlLang string // <html lang="…">
	title    string // <title>
	native   string // 切换控件里代表「本语言」的字样
	menu     string // 下拉菜单里的语言名（语言自称，见下）
	flag     string // 国旗 SVG 的内联内容（24×18 视口）
	aria     string // 切换控件 aria-label
	accept   []string
}

var langSpecs = []langSpec{
	{code: "zh", htmlLang: "zh-CN", title: "RF4 管理后台", native: "中文", menu: "简体中文", flag: flagCN, aria: "语言 / Language", accept: []string{"zh"}},
	{code: "de", htmlLang: "de", title: "RF4 Admin-Konsole", native: "DE", menu: "Deutsch", flag: flagDE, aria: "Sprache", accept: []string{"de"}},
	{code: "en", htmlLang: "en", title: "RF4 Admin Console", native: "EN", menu: "English", flag: flagGB, aria: "Language", accept: []string{"en"}},
	{code: "ru", htmlLang: "ru", title: "RF4 · Панель управления", native: "RU", menu: "Русский", flag: flagRU, aria: "Язык", accept: []string{"ru"}},
	// 日文页的 <title> 不能含中文，否则非 zh 页「零简体中文」的口径在这里破功（汉字不是 CJK 违规，简体字才是）。
	{code: "ja", htmlLang: "ja", title: "RF4 管理コンソール", native: "日本語", menu: "日本語", flag: flagJP, aria: "言語", accept: []string{"ja"}},
	// 法文页：拉丁字母加变音符号（é è ç à），判据与 en/ru 一样是「零 CJK」——
	// 变音符号不在 CJK 区间里，用 cjkRE 判 fr 不会误伤。
	{code: "fr", htmlLang: "fr", title: "RF4 Console d'administration", native: "FR", menu: "Français", flag: flagFR, aria: "Langue", accept: []string{"fr"}},
	// Português do Brasil: latino com acentos (á ã ç õ), fora da faixa CJK.
	{code: "pt", htmlLang: "pt-BR", title: "RF4 Painel de administração", native: "PT", menu: "Português", flag: flagBR, aria: "Idioma", accept: []string{"pt"}},
}

// menu 是下拉菜单里的语言名，口径是**语言自称**（English / Русский / 日本語 / Français），
// 中文写「简体中文」：对照的是 ja「日本語」这种自称写法，也顺带说明是简体。
// 四个非中文名都不含 CJK——这既是 UX，也是「非中文页零中文」那组断言的载体。
//
// 国旗用内联 SVG 不用 emoji：Windows 的 Segoe UI Emoji 没有国旗字形，
// 🇨🇳🇬🇧 在目标平台上会渲染成字母对（CN / GB），等于没有。
// 统一 24×18（4:3），圆角与描边交给 CSS，跟着皮肤走。
const (
	flagCN = "<rect width='24' height='18' fill='#de2910'/><path fill='#ffde00' d='M4.5 2 5.6 5.3 9.1 5.3 6.3 7.4 7.4 10.7 4.5 8.7 1.7 10.7 2.8 7.4 0 5.3 3.5 5.3Z'/><circle cx='9.4' cy='2.6' r='.9' fill='#ffde00'/><circle cx='11.2' cy='4.7' r='.9' fill='#ffde00'/><circle cx='11.2' cy='7.4' r='.9' fill='#ffde00'/><circle cx='9.4' cy='9.5' r='.9' fill='#ffde00'/>"
	flagDE = "<rect width='24' height='6' fill='#000'/><rect y='6' width='24' height='6' fill='#dd0000'/><rect y='12' width='24' height='6' fill='#ffce00'/>"
	flagGB = "<rect width='24' height='18' fill='#012169'/><path d='M0 0 24 18M24 0 0 18' stroke='#fff' stroke-width='3.6'/><path d='M0 0 24 18M24 0 0 18' stroke='#c8102e' stroke-width='1.8'/><path d='M12 0v18M0 9h24' stroke='#fff' stroke-width='6'/><path d='M12 0v18M0 9h24' stroke='#c8102e' stroke-width='3.4'/>"
	flagRU = "<rect width='24' height='6' fill='#fff'/><rect y='6' width='24' height='6' fill='#0039a6'/><rect y='12' width='24' height='6' fill='#d52b1e'/>"
	flagJP = "<rect width='24' height='18' fill='#fff'/><circle cx='12' cy='9' r='5.4' fill='#bc002d'/>"
	flagFR = "<rect width='8' height='18' fill='#0055a4'/><rect x='8' width='8' height='18' fill='#fff'/><rect x='16' width='8' height='18' fill='#ef4135'/>"
	flagBR = "<rect width='24' height='18' fill='#009c3b'/><polygon fill='#ffdf00' points='12,1.6 22.2,9 12,16.4 1.8,9'/><circle cx='12' cy='9' r='3.5' fill='#002776'/>"
)

// langByCode 按 code 取语言；未注册返回 nil。
func langByCode(code string) *langSpec {
	for i := range langSpecs {
		if langSpecs[i].code == code {
			return &langSpecs[i]
		}
	}
	return nil
}

func isLang(v string) bool { return langByCode(v) != nil }

// langCodes 供前端契约测试核对，与前端 i18n.js 的 LANGS 保持一致。
func langCodes() []string {
	out := make([]string, 0, len(langSpecs))
	for _, s := range langSpecs {
		out = append(out, s.code)
	}
	return out
}

// langFromRequest resolves API request language from ?lang=, cookie, or Accept-Language.
func langFromRequest(r *http.Request) (string, bool) {
	if v := r.URL.Query().Get("lang"); isLang(v) {
		return v, true
	}
	if c, err := r.Cookie("lang"); err == nil && isLang(c.Value) {
		return c.Value, false
	}
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag := strings.ToLower(strings.TrimSpace(strings.SplitN(part, ";", 2)[0]))
		if tag == "" {
			continue
		}
		primary := strings.SplitN(tag, "-", 2)[0]
		for _, s := range langSpecs {
			for _, a := range s.accept {
				if primary == a {
					return s.code, false
				}
			}
		}
	}
	return defaultLang, false
}

// renderIndex injects the language settings and localized entity names into index.html
// without rendering a language switcher.
func renderIndex(raw []byte, lang string) []byte {
	cur := langByCode(lang)
	if cur == nil {
		cur = langByCode(webUILang)
	}
	s := string(raw)
	names, _ := json.Marshal(namesForLanguage(cur.code))
	head := `<script>window.__LANG__="` + cur.code + `";window.__ENTITY_NAMES__=` + string(names) + `;</script>`
	s = strings.Replace(s, `<html lang="zh-CN">`, `<html lang="`+cur.htmlLang+`">`, 1)
	s = strings.Replace(s, `<html lang="de">`, `<html lang="`+cur.htmlLang+`">`, 1)
	s = strings.Replace(s, `<title>RF4 管理后台</title>`, `<title>`+cur.title+`</title>`, 1)
	s = strings.Replace(s, `<title>RF4 Admin-Konsole</title>`, `<title>`+cur.title+`</title>`, 1)
	s = strings.Replace(s, `<script type="module" src="app/main.js"></script>`, head+"\n"+`<script type="module" src="app/main.js"></script>`, 1)
	return []byte(s)
}

// handleIndexPage always serves / and /index.html in German with no translation switcher.
func (s *Server) handleIndexPage(w http.ResponseWriter, r *http.Request) {
	if s.webFS == nil {
		http.NotFound(w, r)
		return
	}
	raw, err := fs.ReadFile(s.webFS, "index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(renderIndex(raw, webUILang))
}
