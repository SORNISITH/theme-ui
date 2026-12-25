package themeui

import (
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func light1(hex string) float64 {
	sum := 0.0
	for i, part := range []float64{.2126, .7152, .0722} {
		n, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		v := float64(n) / 255
		if v <= .04045 {
			v /= 12.92
		} else {
			v = math.Pow((v+.055)/1.055, 2.4)
		}
		sum += part * v
	}
	return sum
}

func contrast(a, b string) float64 {
	x, y := light1(a), light1(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func TestThemesAreReadable(t *testing.T) {
	names := map[string]bool{}
	for _, theme := range Themes {
		if names[theme.Name] || theme.check() != nil {
			t.Error("two times or wrong: ", theme.Name)
		}
		names[theme.Name] = true
		if found, ok := Find(theme.Name); !ok || found != theme {
			t.Error("not found: ", theme.Name)
		}
		if theme.Name == "default" {
			continue
		}
		for what, pair := range map[string][2]string{
			"text": {theme.Text, theme.Panel}, "text on bg": {theme.Text, theme.Background}, "text on head": {theme.Text, theme.Head}, "muted": {theme.Muted, theme.Panel}, "muted on bg": {theme.Muted, theme.Background},
			"link": {theme.Primary, theme.Panel}, "link on bg": {theme.Primary, theme.Background}, "button": {theme.OnPrimary, theme.Primary}, "good": {theme.Good, theme.Panel}, "bad": {theme.Bad, theme.Panel}, "warn": {theme.Warn, theme.Panel},
			"on good": {theme.OnPrimary, theme.Good}, "on bad": {theme.OnPrimary, theme.Bad}, "nav": {theme.OnNav, theme.Nav},
		} {
			if c := contrast(pair[0], pair[1]); c < 4.5 {
				t.Errorf("%s: %s %.2f", theme.Name, what, c)
			}
		}
	}
	if len(names) < 11 {
		t.Error("too few themes")
	}
}

func TestPages(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r, saved := gin.New(), ":where(:root){--nz-gap:3px}"
	if err := New(Config{Router: r, Theme: Nord, Pages: map[string]Theme{"/shop": Dracula, "/shop/admin": Zenburn}, Pick: func(c *gin.Context) Theme {
		found, _ := Find(c.Query("theme"))
		return found
	}, CSS: func() string { return saved }}).Init(); err != nil {
		t.Fatal(err)
	}
	html := func(body string) gin.HandlerFunc {
		return func(c *gin.Context) { c.Data(200, "text/html; charset=utf-8", []byte(body)) }
	}
	page := "<!doctype html><html><head hx=1><title>x</title></head><body><header>h</header></body></html>"
	for _, path := range []string{"/a", "/shop", "/shop/x", "/shop/admin", "/shopping"} {
		r.GET(path, html(page))
	}
	r.GET("/nohead", html("<!doctype html><html lang=en>\n<meta charset=utf-8><body>x"))
	r.GET("/part", html("<header>only a part</header>"))
	r.GET("/json", func(c *gin.Context) { c.JSON(200, "<head>") })
	r.GET("/pieces", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		for _, piece := range []string{"<html><he", "ad><title>", "x</title></head>"} {
			_, _ = c.Writer.WriteString(piece)
			if !c.Writer.Written() {
				t.Error("the page looks empty")
			}
		}
	})
	r.GET("/saved", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.Header("ETag", `"1"`)
		http.ServeContent(c.Writer, c.Request, "", time.Unix(1, 0), strings.NewReader(page))
	})
	r.NoRoute(func(c *gin.Context) { c.Data(404, "text/html", []byte(page)) })
	server := httptest.NewServer(r)
	defer server.Close()
	get := func(path string) string {
		res, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Error(path, err)
		}
		return string(body)
	}
	for path, theme := range map[string]Theme{"/a": Nord, "/shop": Dracula, "/shop/x": Dracula, "/shop/admin": Zenburn, "/shopping": Nord, "/gone": Nord, "/a?theme=kanagawa": Kanagawa, "/a?theme=pink": Nord} {
		if body := get(path); !strings.Contains(body, `<head hx=1><style id="nz-theme">`) || !strings.Contains(body, "--nz-bg:"+theme.Background+";") || !strings.HasSuffix(body, "</html>") {
			t.Error(path, body)
		}
	}
	res, err := http.Get(server.URL + "/saved")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.Header.Get("ETag")+res.Header.Get("Last-Modified") != "" {
		t.Error("the browser keeps the old theme: ", res.Header)
	}
	if body := get("/saved"); !strings.HasSuffix(body, "</html>") {
		t.Error(body)
	}
	if body := get("/a"); !strings.Contains(body, `<style id="nz-theme">`+saved+Nord.RootCSS()) {
		t.Error("no saved theme: ", body)
	}
	saved = "</style><script>"
	if body := get("/a"); strings.Contains(body, "<script>") {
		t.Error("the saved theme left its place: ", body)
	}
	saved = ""
	if body := get("/nohead"); !strings.Contains(body, "</style><meta charset") {
		t.Error(body)
	}
	if body := get("/pieces"); !strings.HasPrefix(body, "<html><head><style") || !strings.HasSuffix(body, "x</title></head>") {
		t.Error(body)
	}
	if get("/part") != "<header>only a part</header>" || get("/json") != `"\u003chead\u003e"` {
		t.Error("changed: ", get("/part"), get("/json"))
	}
}

func TestOwnThemeWins(t *testing.T) {
	if css := Nord.CSS(); !strings.HasPrefix(css, ":root{--nz-scheme:dark;") {
		t.Error(css)
	}
	if css := (Theme{Gap: "1rem"}).RootCSS(); css != ":where(:root){--nz-gap:1rem}" {
		t.Error(css)
	}
	for _, wrong := range []Config{{}, {Router: gin.New(), Theme: Theme{Primary: "red}</style>"}}, {Router: gin.New(), Pages: map[string]Theme{"shop": Nord}}, {Router: gin.New(), Pages: map[string]Theme{"/shop": {Font: "a;b"}}}} {
		if New(wrong).Init() == nil {
			t.Error("accepted: ", wrong.Theme)
		}
	}
}
