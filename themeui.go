// Package themeui:
//
//	err := themeui.New(themeui.Config{Router: r, Theme: themeui.Nord}).Init() // before the UI modules
//
// One module only: payui.Config{CSS: themeui.Dracula.CSS()}
// Custom: Theme{Primary: "#a30", Gap: "1rem"}, Config{Pages: map[string]themeui.Theme{"/shop": themeui.GruvboxLight}}
package themeui

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Theme [Public]: colors and shape of all UI modules; an empty field keeps the default of style.md.
type Theme struct {
	Name   string // "nord"
	Scheme string // "light" | "dark" | "light dark"

	Background string // behind the cards
	Panel      string // cards, buttons and fields
	Head       string // head of a card or table
	Line       string // border of cards
	Line2      string // lines inside a card
	Text       string
	Muted      string
	Primary    string // main buttons and links
	OnPrimary  string // text on Primary, Good and Bad
	Good       string
	Bad        string
	Warn       string
	Nav        string // dark bar on top
	OnNav      string

	Font   string // `Inter, sans-serif`
	Gap    string // "12px", between cards
	Round  string // ".6rem"
	Border string // "1px solid #ccc", "0" = none
	Shadow string // "0 1px 4px #0002"
}

// Config [Public]: settings.
type Config struct {
	Router gin.IRouter                // required, the main router
	Theme  Theme                      // themeui.Nord, for all pages; empty = style.md
	Pages  map[string]Theme           // {"/shop": themeui.GruvboxLight}, other theme for an address and all below it
	Pick   func(c *gin.Context) Theme // theme of this visitor; a theme without a Name = Pages, then Theme
	CSS    func() string              // layout.ThemeCSS, the theme saved in layout.config; Theme, Pages and Pick are stronger
}

// Module [Public]: puts the theme on the root of every HTML page.
type Module struct{ config Config }

// New [Public]: creates the module.
func New(config Config) *Module { return &Module{config} }

// Init [Public]: checks the themes and starts the theme; call it before Init of the UI modules.
func (m *Module) Init() error {
	c := m.config
	if c.Router == nil {
		return errors.New("theme-ui: Router is required")
	}
	if err := c.Theme.check(); err != nil {
		return err
	}
	for path, theme := range c.Pages {
		if !strings.HasPrefix(path, "/") {
			return fmt.Errorf("theme-ui: the address %q is like /shop", path)
		}
		if err := theme.check(); err != nil {
			return err
		}
	}
	c.Router.Use(m.handle)
	return nil
}

// fields [Private]: CSS names and values; the first part is colors, the second part is shape.
func (t Theme) fields() (colors, shape [][2]string) {
	return [][2]string{{"scheme", t.Scheme}, {"bg", t.Background}, {"panel", t.Panel}, {"head", t.Head}, {"line", t.Line}, {"line2", t.Line2}, {"text", t.Text}, {"muted", t.Muted},
			{"primary", t.Primary}, {"on-primary", t.OnPrimary}, {"good", t.Good}, {"bad", t.Bad}, {"warn", t.Warn}, {"nav", t.Nav}, {"on-nav", t.OnNav}},
		[][2]string{{"font", t.Font}, {"gap", t.Gap}, {"round", t.Round}, {"border", t.Border}, {"shadow", t.Shadow}}
}

var unsafe = regexp.MustCompile(`[<>{};\\@]|/\*`)

// check [Private]: refuses values that leave their place in the CSS.
func (t Theme) check() error {
	colors, shape := t.fields()
	for _, f := range append(colors, shape...) {
		if unsafe.MatchString(f[1]) {
			return fmt.Errorf("theme-ui: theme %q: wrong value for %s: %q", t.Name, f[0], f[1])
		}
	}
	return nil
}

// rule [Private]: one CSS rule, "" without values.
func rule(selector string, fields [][2]string) string {
	var b strings.Builder
	for _, f := range fields {
		if f[1] != "" && !unsafe.MatchString(f[1]) {
			b.WriteString("--nz-" + f[0] + ":" + f[1] + ";")
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return selector + "{" + strings.TrimSuffix(b.String(), ";") + "}"
}

// CSS [Public]: the theme for one module or page, stronger than the theme of the root.
func (t Theme) CSS() string {
	colors, shape := t.fields()
	return rule(":root", append(colors, shape...))
}

// RootCSS [Public]: the theme for a whole page, weaker than the config of a module.
func (t Theme) RootCSS() string {
	colors, shape := t.fields()
	return rule(":where(:root:not([data-theme=light],[data-theme=dark]))", colors) + rule(":where(:root)", shape)
}

// Find [Public]: returns a built-in theme by name, for a setting or a menu.
func Find(name string) (Theme, bool) {
	for _, t := range Themes {
		if t.Name == name {
			return t, true
		}
	}
	return Theme{}, false
}

// theme [Private]: returns the theme of a request; the longest address in Pages wins.
func (m *Module) theme(c *gin.Context) Theme {
	if m.config.Pick != nil {
		if t := m.config.Pick(c); t.Name != "" {
			return t
		}
	}
	best, found := "", m.config.Theme
	for path, t := range m.config.Pages {
		base := strings.TrimRight(path, "/")
		if (c.Request.URL.Path == path || strings.HasPrefix(c.Request.URL.Path, base+"/")) && len(path) > len(best) {
			best, found = path, t
		}
	}
	return found
}

// handle [Private]: adds the theme to HTML answers.
func (m *Module) handle(c *gin.Context) {
	css := m.theme(c).RootCSS()
	if m.config.CSS != nil {
		if saved := m.config.CSS(); !strings.Contains(saved, "<") {
			css = saved + css
		}
	}
	if css == "" || c.Request.Method != http.MethodGet {
		return
	}
	w := &writer{ResponseWriter: c.Writer, style: []byte(`<style id="nz-theme">` + css + "</style>")}
	c.Writer = w
	defer func() { w.send(); c.Writer = w.ResponseWriter }()
	c.Next()
}

var head = regexp.MustCompile(`(?i)<head(\s[^>]*)?>|<meta\s`)

// writer [Private]: holds the start of an HTML page until the head is there.
type writer struct {
	gin.ResponseWriter
	style, held []byte
	done        bool
}

// Write [Public]: adds the theme after <head>, everything else goes through.
func (w *writer) Write(data []byte) (int, error) {
	if !w.done && len(w.held) == 0 {
		h := w.Header()
		w.done = w.ResponseWriter.Written() || !strings.HasPrefix(h.Get("Content-Type"), "text/html") || h.Get("Content-Encoding") != "" || w.Status() == http.StatusPartialContent
	}
	if w.done {
		return w.ResponseWriter.Write(data)
	}
	w.held = append(w.held, data...)
	at := head.FindIndex(w.held)
	if at == nil {
		if len(w.held) > 4096 {
			return len(data), w.send()
		}
		return len(data), nil
	}
	i := at[1]
	if bytes.EqualFold(w.held[at[0]:at[0]+5], []byte("<meta")) {
		i = at[0]
	}
	// These describe the page without the theme: a browser would keep the old theme.
	w.Header().Del("ETag")
	w.Header().Del("Last-Modified")
	if n, err := strconv.Atoi(w.Header().Get("Content-Length")); err == nil {
		w.Header().Set("Content-Length", strconv.Itoa(n+len(w.style)))
	}
	w.held = bytes.Join([][]byte{w.held[:i], w.style, w.held[i:]}, nil)
	return len(data), w.send()
}

// send [Private]: sends what is held.
func (w *writer) send() error {
	held := w.held
	w.done, w.held = true, nil
	if len(held) == 0 {
		return nil
	}
	_, err := w.ResponseWriter.Write(held)
	return err
}

// WriteString [Public]: like Write.
func (w *writer) WriteString(text string) (int, error) { return w.Write([]byte(text)) }

// Flush [Public]: sends everything now.
func (w *writer) Flush() { _ = w.send(); w.ResponseWriter.Flush() }

// Written [Public]: reports if an answer is there, also when it is still held.
func (w *writer) Written() bool { return len(w.held) > 0 || w.ResponseWriter.Written() }
