// Demo of file-ui: go run ./example, then open http://127.0.0.1:8151
package main

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	fileui "github.com/SORNISITH/file-ui"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

// fakeFile [Private]: one file returned by the fake API.
type fakeFile struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Size      int64     `json:"size"`
	Public    bool      `json:"public"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

// fakeAPI [Private]: in-memory stand-in for file-api.
type fakeAPI struct {
	mu    sync.Mutex
	files map[string]fakeFile
	data  map[string][]byte
	n     int
}

// list [Private]: newest files first.
func (f *fakeAPI) list(c *gin.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]fakeFile, 0, len(f.files))
	for _, file := range f.files {
		out = append(out, file)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	c.JSON(http.StatusOK, out)
}

// upload [Private]: saves a multipart "file" field.
func (f *fakeAPI) upload(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "send a form with a file field"})
		return
	}
	in, err := header.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer in.Close()
	content, err := io.ReadAll(in)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	kind := http.DetectContentType(content)
	if i := strings.IndexByte(kind, ';'); i >= 0 {
		kind = kind[:i]
	}
	f.mu.Lock()
	f.n++
	id := fmt.Sprintf("file%d", f.n)
	file := fakeFile{ID: id, Name: header.Filename, Type: kind, Size: int64(len(content)), Public: c.Query("public") == "1", URL: "/api/files/" + id, CreatedAt: time.Now().UTC()}
	f.files[id], f.data[id] = file, content
	f.mu.Unlock()
	c.JSON(http.StatusCreated, file)
}

// open [Private]: returns the content of one file.
func (f *fakeAPI) open(c *gin.Context) {
	id := c.Param("id")
	f.mu.Lock()
	file, ok := f.files[id]
	content := f.data[id]
	f.mu.Unlock()
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	c.Data(http.StatusOK, file.Type, content)
}

// remove [Private]: deletes one file.
func (f *fakeAPI) remove(c *gin.Context) {
	id := c.Param("id")
	f.mu.Lock()
	delete(f.files, id)
	delete(f.data, id)
	f.mu.Unlock()
	c.Status(http.StatusNoContent)
}

// seed [Private]: adds one picture to the fake API.
func (f *fakeAPI) seed() {
	png, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	check(err)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	id := fmt.Sprintf("file%d", f.n)
	f.files[id] = fakeFile{ID: id, Name: "dot.png", Type: "image/png", Size: int64(len(png)), Public: true, URL: "/api/files/" + id, CreatedAt: time.Now().UTC()}
	f.data[id] = png
}

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(c.Writer, gin.H{"Themes": themeui.Themes, "Theme": theme}); err != nil {
			log.Print(err)
		}
	})
	api := &fakeAPI{files: map[string]fakeFile{}, data: map[string][]byte{}}
	api.seed()
	r.GET("/api/files", api.list)
	r.POST("/api/files", api.upload)
	r.GET("/api/files/:id", api.open)
	r.DELETE("/api/files/:id", api.remove)
	check(fileui.New(fileui.Config{Router: r, API: "/api/files", Prefix: "/files", Title: "Demo files", Style: "grid", HomeURL: "/"}).Init())
	check(r.Run("127.0.0.1:8151"))
}
