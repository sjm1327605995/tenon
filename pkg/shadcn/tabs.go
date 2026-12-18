package shadcn

import (
	"github.com/sjm1327605995/tenon/pkg/primitives"
	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

// ---- Tabs ----

type TabsProps struct {
	Tabs     []string
	Active   int
	OnChange func(int)
}

// Tabs 渲染分段式标签栏（内容区由外部按 Active 渲染）。
func Tabs(p TabsProps) *ui.Node { return ui.Use(tabs, p) }

func tabs(p TabsProps) *ui.Node {
	th := ui.UseTheme()
	// shadcn v4: list h-9 bg-muted rounded-lg p-[3px]；trigger text-sm font-medium rounded-md, active bg-background shadow-sm。
	kids := []*ui.Node{ui.Style(ui.Row, ui.ItemsCenter, ui.Height(36), ui.Gap(2), ui.Padding(3),
		ui.Radius(radiusLg(th)), ui.Bg(th.Muted)),
		ui.ArrowNav(ui.NavHorizontal)} // 左右方向键在标签间移动焦点（WAI-ARIA tabs）
	for i, label := range p.Tabs {
		active := i == p.Active
		idx := i
		kids = append(kids, ui.Use(tabItem, tabItemProps{
			label:  label,
			active: active,
			onClick: func() {
				if p.OnChange != nil {
					p.OnChange(idx)
				}
			},
		}))
	}
	return ui.Div(kids...)
}

type tabItemProps struct {
	label   string
	active  bool
	onClick func()
}

func tabItem(p tabItemProps) *ui.Node {
	th := ui.UseTheme()
	hovered, _, ia := ui.UseInteraction()
	st := []ui.StyleOpt{ui.Height(30), ui.PaddingXY(12, 0), ui.Radius(radiusMd(th)), ui.ItemsCenter, ui.JustifyCenter}
	fg := th.MutedForeground
	if p.active {
		bg := th.Background
		if isDark(th) {
			bg = over(th.Input, th.Muted, 0.55)
			st = append(st, ui.Border(1, th.Input))
		}
		st = append(st, ui.Bg(bg), shadowSm())
		fg = th.Foreground
	} else if hovered {
		fg = th.Foreground
	}
	return ui.Button(
		ui.Style(st...),
		ui.AccessibilityRoleOf(ui.AccessibilityRadioButton), ui.AccessibilitySelected(p.active),
		ui.OnClick(p.onClick), ia,
		ui.Text(p.label, ui.FontSize(14), ui.Medium, ui.TextColor(fg)),
	)
}

// ---- React-style Compound Tabs (powered by pkg/primitives) ----

// TabsRootProps configures a React-style compound Tabs container.
type TabsRootProps struct {
	Value        string // non-empty => controlled
	DefaultValue string // initial tab value when uncontrolled
	OnChange     func(string)
}

// TabsRoot provides compound Tabs state to TabsList, TabsTrigger and TabsContent.
func TabsRoot(p TabsRootProps, children ...*ui.Node) *ui.Node {
	return primitives.TabsRoot(primitives.TabsRootProps{
		Value:        p.Value,
		DefaultValue: p.DefaultValue,
		OnChange:     p.OnChange,
		Style:        []ui.StyleOpt{ui.Column, ui.Gap(8)},
	}, children...)
}

// TabsList renders the shadcn-styled segmented tablist bar.
func TabsList(children ...*ui.Node) *ui.Node {
	return ui.Use(tabsListC, nodesProps{children: children})
}

func tabsListC(p nodesProps) *ui.Node {
	th := ui.UseTheme()
	return primitives.TabsList(primitives.TabsListProps{
		Style: []ui.StyleOpt{
			ui.Row, ui.ItemsCenter, ui.Height(36), ui.Gap(2), ui.Padding(3),
			ui.Radius(radiusLg(th)), ui.Bg(th.Muted),
		},
	}, p.children...)
}

// TabsTrigger renders a shadcn-styled trigger inside TabsList.
func TabsTrigger(value string, children ...*ui.Node) *ui.Node {
	return ui.Use(tabsTriggerC, tabsTriggerProps{value: value, children: children})
}

type tabsTriggerProps struct {
	value    string
	children []*ui.Node
}

func tabsTriggerC(p tabsTriggerProps) *ui.Node {
	th := ui.UseTheme()
	return primitives.TabsTrigger(primitives.TabsTriggerProps{
		Value: p.value,
		Render: func(active, hovered, _ bool) *ui.Node {
			st := []ui.StyleOpt{
				ui.Row, ui.Height(30), ui.PaddingXY(12, 0), ui.Radius(radiusMd(th)),
				ui.ItemsCenter, ui.JustifyCenter, ui.Gap(6), ui.FontSize(14), ui.Medium,
			}
			fg := th.MutedForeground
			if active {
				bg := th.Background
				if isDark(th) {
					bg = over(th.Input, th.Muted, 0.55)
					st = append(st, ui.Border(1, th.Input))
				}
				st = append(st, ui.Bg(bg), shadowSm())
				fg = th.Foreground
			} else if hovered {
				fg = th.Foreground
			}
			st = append(st, ui.TextColor(fg))
			return ui.Div(append([]*ui.Node{ui.Style(st...)}, p.children...)...)
		},
	})
}

// TabsContent renders children only when the enclosing TabsRoot value matches.
func TabsContent(value string, children ...*ui.Node) *ui.Node {
	return primitives.TabsContent(value, children...)
}

// ---- Toggle ----

type ToggleProps struct {
	Pressed  bool
	OnChange func(bool)
	children []*ui.Node
}

func Toggle(p ToggleProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(toggle, p)
}

func toggle(p ToggleProps) *ui.Node {
	th := ui.UseTheme()
	hovered, _, ia := ui.UseInteraction()
	// shadcn v4: h-9 min-w-9 rounded-md px-2；hover bg-muted；on bg-accent text-accent-foreground。
	st := []ui.StyleOpt{ui.Height(36), ui.MinWidth(36), ui.PaddingXY(8, 0), ui.Radius(radiusMd(th)),
		ui.ItemsCenter, ui.JustifyCenter, ui.TextColor(th.Foreground)}
	switch {
	case p.Pressed:
		st = append(st, ui.Bg(th.Accent), ui.TextColor(th.AccentForeground))
	case hovered:
		st = append(st, ui.Bg(th.Muted))
	}
	attrs := []*ui.Node{
		ui.Style(st...),
		ui.AccessibilityRoleOf(ui.AccessibilityCheckbox), ui.AccessibilitySelected(p.Pressed),
		ui.OnClick(func() {
			if p.OnChange != nil {
				p.OnChange(!p.Pressed)
			}
		}),
		ia,
	}
	return ui.Button(append(attrs, p.children...)...)
}

// ---- ToggleGroup ----

type ToggleGroupProps struct {
	Value    string
	Options  []string
	OnChange func(string)
}

// ToggleGroup 是单选的分段切换组。
func ToggleGroup(p ToggleGroupProps) *ui.Node { return ui.Use(toggleGroup, p) }

func toggleGroup(p ToggleGroupProps) *ui.Node {
	th := ui.UseTheme()
	// shadcn v4 outline: 连成一体的带边框分组，选中项 bg-accent。
	kids := []*ui.Node{ui.Style(ui.Row, ui.ItemsCenter, ui.Radius(radiusMd(th)),
		ui.Border(1, th.Border), ui.Clip)}
	for _, opt := range p.Options {
		o := opt
		active := opt == p.Value
		st := []ui.StyleOpt{ui.Height(36), ui.PaddingXY(12, 0), ui.ItemsCenter, ui.JustifyCenter,
			ui.TextColor(th.Foreground)}
		if active {
			st = append(st, ui.Bg(th.Accent), ui.TextColor(th.AccentForeground))
		}
		kids = append(kids, ui.Button(
			ui.Style(st...),
			ui.AccessibilityRoleOf(ui.AccessibilityRadioButton), ui.AccessibilitySelected(active),
			ui.OnClick(func() {
				if p.OnChange != nil {
					p.OnChange(o)
				}
			}),
			ui.Text(opt, ui.FontSize(14)),
		))
	}
	return ui.Div(kids...)
}
