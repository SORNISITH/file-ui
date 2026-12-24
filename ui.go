// Package fileui:
//
//	ui := fileui.New(fileui.Config{Router: r, API: "/api/files", LoginURL: "/login"})
//	err := ui.Init()
//
// Routes: GET /files  GET /files/:file
// In file-api: fileapi.Config{UI: fileui.New(fileui.Config{Prefix: "/files", Theme: "dark"})}
// Custom: Config{Title: "Documents", CSS: ":root{--primary:#0a7}"}
package fileui

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed web
var webFS embed.FS

var styles = []string{"list", "grid", "folder", "film", "split"}

var pageTemplate = template.Must(template.ParseFS(webFS, "web/page.html"))

// Config [Public]: settings and dependencies.
type Config struct {
	Router gin.IRouter // not needed with fileapi.Config{UI: ui}
	// Prefix: "/files" (default)
	Prefix string
	// API: "/api/files" (default)
	API string
	// LoginURL: "/login" -> sign-in link
	LoginURL string
	// HomeURL: "/" (default) -> back link
	HomeURL string
	// Title: "Your files" (default)
	Title string
	// Style: "list" (default) | "grid" | "folder" | "film" | "split"
	Style string
	// Theme: "auto" (default) | "light" | "dark"
	Theme string
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; small screens keep 1
	Scale float64
	// CSS: ":root{--primary:#0a7}" -> added to the page
	CSS string
}

// Host [Public]: settings from file-api; used for empty Config fields.
type Host struct {
	Prefix, API, LoginURL string
	MaxSize               int64    // bytes of one file, 0 = not known
	Types                 []string // []string{"image/png"}, empty = not known
}

// Module [Public]: page to upload and manage files.
type Module struct{ config Config }

// New [Public]: creates the module.
func New(config Config) *Module { return &Module{config: config} }

// Init [Public]: mounts the page.
func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("file-ui: Router is required")
	}
	return m.Mount(m.config.Router, Host{})
}

// Mount [Public]: mounts the page with the settings of file-api.
func (m *Module) Mount(router gin.IRouter, host Host) error {
	c := m.settings(host)
	if c.Theme != "auto" && c.Theme != "light" && c.Theme != "dark" {
		return fmt.Errorf("file-ui: unknown Theme %q", c.Theme)
	}
	if !slices.Contains(styles, c.Style) {
		return fmt.Errorf("file-ui: Style must be one of %v (got %q)", styles, c.Style)
	}
	if !(c.Scale >= 0.5 && c.Scale <= 3) {
		return errors.New("file-ui: Scale must be 0.5 to 3")
	}
	var page bytes.Buffer
	if err := pageTemplate.Execute(&page, struct {
		Config
		CSS     template.CSS
		MaxSize int64
		Accept  string
		Base    string
	}{c, template.CSS(c.CSS), host.MaxSize, strings.Join(host.Types, ","), basePath(router) + c.Prefix}); err != nil {
		return fmt.Errorf("file-ui: %w", err)
	}
	router.GET(c.Prefix, func(g *gin.Context) { g.Data(http.StatusOK, "text/html; charset=utf-8", page.Bytes()) })
	router.GET(c.Prefix+"/:file", serveFile)
	return nil
}

// settings [Private]: fills empty Config fields from the host, then with defaults.
func (m *Module) settings(host Host) Config {
	c := m.config
	for _, f := range []struct {
		field          *string
		host, fallback string
	}{
		{&c.Prefix, host.Prefix, "/files"},
		{&c.API, host.API, "/api/files"},
		{&c.LoginURL, host.LoginURL, ""},
		{&c.HomeURL, "", "/"},
		{&c.Title, "", "Your files"},
		{&c.Style, "", styles[0]},
		{&c.Theme, "", "auto"},
	} {
		if *f.field == "" {
			*f.field = f.host
		}
		if *f.field == "" {
			*f.field = f.fallback
		}
	}
	if c.Scale == 0 {
		c.Scale = 1.5
	}
	c.Prefix = strings.TrimRight(c.Prefix, "/")
	return c
}

// serveFile [Route]: GET /files/:file
func serveFile(c *gin.Context) {
	name := c.Param("file")
	if style, ok := strings.CutSuffix(name, ".css"); name != "page.js" && name != "page.css" && !(ok && slices.Contains(styles, style)) {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.FileFromFS("web/"+name, http.FS(webFS))
}

// basePath [Private]: returns the address of a router group, "" for the main router.
func basePath(router gin.IRouter) string {
	if group, ok := router.(interface{ BasePath() string }); ok {
		return strings.TrimRight(group.BasePath(), "/")
	}
	return ""
}
