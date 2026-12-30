# file-ui: Upload page for Go

**[Example](https://sornisith.github.io/example/file-ui)**

A ready page to upload, open, share and delete files, in five styles. It talks to the API of `file-api`. Use it alone in a Gin app or let `file-api` mount it.

![file-ui](screenshot.png)

## Configuration

`file-api` uses this page by default. To change it:

```go
ui := fileui.New(fileui.Config{Prefix: "/files", Style: "folder"})
err := fileapi.New(fileapi.Config{Router: router, Auth: auth, DB: db.DB, UI: ui /* ... */}).Init()
```

Alone:

```go
err := fileui.New(fileui.Config{Router: router, API: "/api/files", LoginURL: "/login"}).Init()
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | needed for `Init`, not with `fileapi.Config{UI: ui}` |
| `Prefix` | `string` | `"/files"`; in `file-api`: `"/api/files/ui"` |
| `API` | `string` | `"/api/files"` |
| `LoginURL` | `string` | none; in `file-api`: the login page of `auth-api` |
| `HomeURL` | `string` | `"/"` |
| `Title` | `string` | `"Your files"` |
| `Style` | `string` | `"list"`, see below |
| `Theme` | `string` | `"auto"`, `"light"`, `"dark"` |
| `Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; screens under 1000px always `1` |
| `CSS` | `string` | none; added to the page |

### Styles

| Style | Look |
| --- | --- |
| `list` | compact lines, upload bar on top |
| `grid` | wall of pictures |
| `folder` | paper folder with a tab |
| `film` | photo strips on a light table |
| `split` | one colored half to drop files |

## Custom

```go
fileui.Config{
	Title: "Documents",
	Style: "folder",
	CSS:   ":root{--folder:#f2c14e;--primary:#3b2a06}",
}
```

## Theme

Colors, font, gap, corners, borders and shadows come from [theme-ui](https://github.com/SORNISITH/theme-ui). Without it: the default look, light or dark.

```go
themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init() // all UI modules
fileui.Config{CSS: themeui.Dracula.CSS()}   // only this one
```

## API

- `fileui.New(config Config) *Module`
- `(m *Module) Init() error`
- `(m *Module) Mount(router gin.IRouter, host Host) error`
- `fileui.Host`: `Prefix`, `API`, `LoginURL`, `MaxSize`, `Types`

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/files` | page |
| `GET` | `/files/:file` | script and styles |

## Features

- Drop files anywhere on the page or choose them, more than one at a time, with a progress bar.
- Private or for everyone with the link, copy link, delete.
- The page has no secrets: the API checks every request.
- Pictures in the list are the full files, there are no small copies.
