# theme-ui: One theme for all UI modules for Go

**[Example](https://sornisith.github.io/example/theme-ui)**

One place for colors, font, gap, corners, borders and shadows of all UI modules. Set a theme on the root and every page and card follows it. A module with its own config keeps its own look.

![theme-ui](screenshot.png)

## Configuration

```go
// before Init of the UI modules
err := themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init()
```

One module only, with or without a root theme:

```go
payui.Config{CSS: themeui.Dracula.CSS()}
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | required, the main router |
| `Theme` | `themeui.Theme` | the look of `style.md`, light or dark like the device |
| `Pages` | `map[string]Theme` | none; `{"/shop": themeui.GruvboxLight}` for an address and all below it |
| `Pick` | `func(c *gin.Context) Theme` | none; theme of this visitor |
| `CSS` | `func() string` | none; `layout.ThemeCSS` = the theme saved in `layout.config` |

### Which theme wins

| Order | Set by |
| --- | --- |
| 1 | `CSS` of the module: `payui.Config{CSS: ...}` |
| 2 | `Theme: "light"` or `"dark"` of the module: default colors |
| 3 | `Config.Pick` |
| 4 | `Config.Pages` |
| 5 | `Config.Theme` |
| 6 | `Config.CSS` |

### Built-in themes

| Light | Dark |
| --- | --- |
| `Default` (light or dark) | `GruvboxDark` `Nord` `Dracula` `TokyoNight` |
| `GruvboxLight` `CatppuccinLatte` | `CatppuccinMocha` `SolarizedDark` `OneDark` `Kanagawa` |
| `SolarizedLight` `ModusOperandi` | `Everforest` `RosePine` `Zenburn` `ModusVivendi` |

## Custom

```go
my := themeui.Nord
my.Primary, my.Gap, my.Round = "#ebcb8b", "8px", ".5rem"

themeui.Theme{Gap: "1rem"} // only the gap, the rest is the default

themeui.Config{Pick: func(c *gin.Context) themeui.Theme { // the visitor chooses
	name, _ := c.Cookie("theme")
	theme, _ := themeui.Find(name)
	return theme
}}
```

In your own pages and UI modules:

```css
color: var(--nz-text, #222); background: var(--nz-panel, #fff);
```

| Field | CSS | Field | CSS |
| --- | --- | --- | --- |
| `Background` | `--nz-bg` | `Good` | `--nz-good` |
| `Panel` | `--nz-panel` | `Bad` | `--nz-bad` |
| `Head` | `--nz-head` | `Warn` | `--nz-warn` |
| `Line` | `--nz-line` | `Nav` `OnNav` | `--nz-nav` `--nz-on-nav` |
| `Line2` | `--nz-line2` | `Font` | `--nz-font` |
| `Text` | `--nz-text` | `Gap` | `--nz-gap` |
| `Muted` | `--nz-muted` | `Round` | `--nz-round` |
| `Primary` `OnPrimary` | `--nz-primary` `--nz-on-primary` | `Border` `Shadow` | `--nz-border` `--nz-shadow` |

## API

- `themeui.New(config Config) *Module`, `(m *Module) Init() error`
- `(t Theme) CSS() string`: for the `CSS` field of a module
- `(t Theme) RootCSS() string`: for a whole page, weaker than the config of a module
- `themeui.Themes []Theme`, `themeui.Find(name string) (Theme, bool)`

## Endpoints

None: it adds a `<style>` to the head of HTML pages.

## Limits

- Pages compressed before they reach this module are not changed; start compression first.
- `Pick` with a different theme for each visitor: do not cache these pages in a shared cache.
- The names are the names of the color themes for Emacs and Neovim; the colors are changed a little so that all text is easy to read.
