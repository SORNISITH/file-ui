package fileui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func get(router *gin.Engine, path string) (int, string) {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Code, w.Body.String()
}

func TestPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	host := Host{Prefix: "/f/ui", API: "/f", LoginURL: "/in", MaxSize: 99, Types: []string{"image/png", "application/pdf"}}
	mounted := gin.New()
	if err := New(Config{CSS: ":root{--primary:#0a7}"}).Mount(mounted, host); err != nil {
		t.Fatal(err)
	}
	code, page := get(mounted, "/f/ui")
	for _, text := range []string{`data-api="/f"`, `src="/f/ui/page.js"`, `href="/f/ui/list.css"`, "--primary:#0a7", `--scale:1.5"`, `data-max="99"`, `accept="image/png,application/pdf"`, `href="/in"`} {
		if code != 200 || !strings.Contains(page, text) {
			t.Errorf("%d: missing %s", code, text)
		}
	}
	for _, style := range styles {
		alone := gin.New()
		if err := New(Config{Router: alone, Style: style, Theme: "dark"}).Init(); err != nil {
			t.Fatal(err)
		}
		if _, page := get(alone, "/files"); !strings.Contains(page, "/files/"+style+".css") || !strings.Contains(page, `data-theme="dark"`) {
			t.Errorf("%s: wrong page", style)
		}
		if code, css := get(alone, "/files/"+style+".css"); code != 200 || !strings.Contains(css, "var(--") {
			t.Errorf("%s.css = %d", style, code)
		}
	}
	if _, css := get(mounted, "/f/ui/page.css"); !strings.Contains(css, "--bg:var(--nz-bg,") {
		t.Error("page.css does not follow the theme")
	}
	for file, want := range map[string]int{"page.js": 200, "page.css": 200, "page.html": 404, "x.css": 404, ".css": 404} {
		if code, _ := get(mounted, "/f/ui/"+file); code != want {
			t.Errorf("%s = %d", file, code)
		}
	}
}

func TestWrongConfig(t *testing.T) {
	for name, config := range map[string]Config{
		"router": {}, "style": {Router: gin.New(), Style: "pink"}, "theme": {Router: gin.New(), Theme: "pink"}, "scale": {Router: gin.New(), Scale: 9},
	} {
		if New(config).Init() == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
