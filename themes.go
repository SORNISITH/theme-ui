package themeui

const mono = `Iosevka,"Iosevka Term",ui-monospace,Menlo,Consolas,"Noto Sans Khmer",monospace`

// Built-in themes [Public]: Default is style.md, the others follow color themes of Emacs and Neovim.
var (
	Default = Theme{Name: "default", Scheme: "light dark", Background: "light-dark(#f2f2f2,#14171b)", Panel: "light-dark(#fff,#1c2025)", Head: "light-dark(#e9e9e9,#272c33)",
		Line: "light-dark(#c8c8c8,#3d444d)", Line2: "light-dark(#dcdcdc,#2e343b)", Text: "light-dark(#222,#dfe3e8)", Muted: "light-dark(#636363,#9ba4ae)",
		Primary: "light-dark(#1f5fa8,#7db7f2)", OnPrimary: "light-dark(#fff,#08213a)", Good: "light-dark(#1a7f37,#62cf7f)", Bad: "light-dark(#c0392b,#ff8f82)", Warn: "light-dark(#8a5a00,#e6b450)",
		Nav: "#1f2d3d", OnNav: "#fff", Font: mono, Gap: "12px", Round: "0", Border: "1px solid var(--nz-line)", Shadow: "none"}

	GruvboxDark     = dark("gruvbox-dark", "#282828", "#32302f", "#3c3836", "#665c54", "#504945", "#ebdbb2", "#bdae93", "#83a598", "#282828", "#b8bb26", "#fb7a68", "#fabd2f", "#1d2021")
	GruvboxLight    = light("gruvbox-light", "#f2e5bc", "#fbf1c7", "#ebdbb2", "#bdae93", "#d5c4a1", "#3c3836", "#665c54", "#076678", "#fbf1c7", "#5f5b0a", "#9d0006", "#7c4f00", "#3c3836", "#fbf1c7")
	Nord            = dark("nord", "#2e3440", "#3b4252", "#434c5e", "#5b6780", "#4c566a", "#eceff4", "#c3ccdb", "#88c0d0", "#2e3440", "#a3be8c", "#eba0a6", "#ebcb8b", "#242933")
	Dracula         = dark("dracula", "#282a36", "#343746", "#44475a", "#6272a4", "#4b4f66", "#f8f8f2", "#b9c0dc", "#bd93f9", "#282a36", "#50fa7b", "#ff8585", "#f1fa8c", "#191a21")
	TokyoNight      = dark("tokyo-night", "#1a1b26", "#24283b", "#292e42", "#414868", "#343a55", "#c0caf5", "#9aa5ce", "#7aa2f7", "#1a1b26", "#9ece6a", "#f7768e", "#e0af68", "#16161e")
	CatppuccinMocha = dark("catppuccin-mocha", "#181825", "#1e1e2e", "#313244", "#585b70", "#45475a", "#cdd6f4", "#a6adc8", "#89b4fa", "#1e1e2e", "#a6e3a1", "#f38ba8", "#f9e2af", "#11111b")
	CatppuccinLatte = light("catppuccin-latte", "#e6e9ef", "#fafbfd", "#dce0e8", "#acb0be", "#ccd0da", "#4c4f69", "#5c5f77", "#1a5ae0", "#ffffff", "#2b7a1c", "#c40d35", "#875300", "#4c4f69", "#eff1f5")
	SolarizedDark   = dark("solarized-dark", "#002b36", "#073642", "#0d4452", "#3b6671", "#1f4f5b", "#eee8d5", "#a3b1b1", "#53ade8", "#002b36", "#b1c100", "#ff8f87", "#e0ad1c", "#00212b")
	SolarizedLight  = light("solarized-light", "#eee8d5", "#fdf6e3", "#e6dfca", "#bdb59f", "#d6cfba", "#073642", "#556a71", "#1a69a4", "#fdf6e3", "#5a6600", "#bd211d", "#7d5b00", "#073642", "#fdf6e3")
	OneDark         = dark("one-dark", "#21252b", "#282c34", "#333842", "#5c6370", "#3e4451", "#d7dae0", "#abb2bf", "#61afef", "#21252b", "#98c379", "#ec8f96", "#e5c07b", "#181a1f")
	Kanagawa        = dark("kanagawa", "#1f1f28", "#2a2a37", "#363646", "#54546d", "#3f3f52", "#dcd7ba", "#a6a69c", "#7e9cd8", "#16161d", "#98bb6c", "#f08a94", "#e6c384", "#16161d")
	Everforest      = dark("everforest", "#2d353b", "#343f44", "#3d484d", "#5c6a72", "#475258", "#d3c6aa", "#b3bbae", "#a7c080", "#2d353b", "#83c092", "#f0a0a1", "#dbbc7f", "#232a2e")
	RosePine        = dark("rose-pine", "#191724", "#1f1d2e", "#26233a", "#524f67", "#403d52", "#e0def4", "#a39fbd", "#c4a7e7", "#191724", "#9ccfd8", "#eb6f92", "#f6c177", "#12101a")
	Zenburn         = dark("zenburn", "#383838", "#3f3f3f", "#4f4f4f", "#6f6f6f", "#5a5a5a", "#dcdccc", "#c0c0b0", "#8cd0d3", "#2b2b2b", "#9fc59f", "#ecb3b3", "#f0dfaf", "#2b2b2b")
	ModusOperandi   = light("modus-operandi", "#f2f2f2", "#ffffff", "#e0e0e0", "#9f9f9f", "#c4c4c4", "#000000", "#595959", "#0031a9", "#ffffff", "#006800", "#a60000", "#6f5500", "#1e1e1e", "#ffffff")
	ModusVivendi    = dark("modus-vivendi", "#000000", "#1e1e1e", "#303030", "#646464", "#535353", "#ffffff", "#a8a8a8", "#2fafff", "#000000", "#44bc44", "#ff7f79", "#d0bc00", "#0d0e1c")

	// Themes: all built-in themes, for a menu.
	Themes = []Theme{Default, GruvboxDark, GruvboxLight, Nord, Dracula, TokyoNight, CatppuccinMocha, CatppuccinLatte, SolarizedDark, SolarizedLight, OneDark, Kanagawa, Everforest, RosePine, Zenburn, ModusOperandi, ModusVivendi}
)

// light [Private]: a light theme with the shape of the default.
func light(name, bg, panel, head, line, line2, text, muted, primary, onPrimary, good, bad, warn, nav, onNav string) Theme {
	return Theme{Name: name, Scheme: "light", Background: bg, Panel: panel, Head: head, Line: line, Line2: line2, Text: text, Muted: muted, Primary: primary, OnPrimary: onPrimary, Good: good, Bad: bad, Warn: warn, Nav: nav, OnNav: onNav}
}

// dark [Private]: a dark theme with the shape of the default.
func dark(name, bg, panel, head, line, line2, text, muted, primary, onPrimary, good, bad, warn, nav string) Theme {
	t := light(name, bg, panel, head, line, line2, text, muted, primary, onPrimary, good, bad, warn, nav, text)
	t.Scheme = "dark"
	return t
}
