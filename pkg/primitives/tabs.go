package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// TabsOrientation configures roving arrow-key direction on TabsList.
type TabsOrientation int

const (
	TabsHorizontal TabsOrientation = iota
	TabsVertical
)

// TabsContextValue is shared between TabsRoot, TabsList, TabsTrigger and
// TabsContent via ui.Context so styled kits can build React-like compound APIs.
type TabsContextValue struct {
	Value       string
	SetValue    func(string)
	Orientation TabsOrientation
}

var tabsContext = ui.CreateContext(TabsContextValue{})

// UseTabs reads the enclosing TabsRoot state.
func UseTabs() TabsContextValue { return ui.UseContext(tabsContext) }

// TabsRootProps configures a headless compound Tabs container.
type TabsRootProps struct {
	Value        string // non-empty => controlled
	DefaultValue string // initial value when uncontrolled
	OnChange     func(string)
	Orientation  TabsOrientation
	Style        []ui.StyleOpt
	children     []*ui.Node
}

// TabsRoot provides tabs state to TabsList, TabsTrigger and TabsContent.
func TabsRoot(p TabsRootProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(tabsRoot, p)
}

func tabsRoot(p TabsRootProps) *ui.Node {
	val, setVal := UseControllableString(p.Value, p.DefaultValue, p.OnChange)
	ctx := TabsContextValue{
		Value:       val,
		SetValue:    setVal,
		Orientation: p.Orientation,
	}
	kids := p.children
	if len(p.Style) > 0 {
		kids = append([]*ui.Node{ui.Style(p.Style...)}, kids...)
	}
	return tabsContext.Provider(ctx, ui.Div(kids...))
}

// TabsListProps configures the headless tablist wrapper with roving arrow nav.
type TabsListProps struct {
	Style    []ui.StyleOpt
	children []*ui.Node
}

// TabsList groups triggers and wires WAI-ARIA roving arrow-key navigation.
func TabsList(p TabsListProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(tabsList, p)
}

func tabsList(p TabsListProps) *ui.Node {
	ctx := UseTabs()
	dir := ui.NavHorizontal
	if ctx.Orientation == TabsVertical {
		dir = ui.NavVertical
	}
	nodes := make([]*ui.Node, 0, len(p.children)+2)
	if len(p.Style) > 0 {
		nodes = append(nodes, ui.Style(p.Style...))
	}
	nodes = append(nodes, ui.ArrowNav(dir))
	nodes = append(nodes, p.children...)
	return ui.Div(nodes...)
}

// TabsTriggerProps configures a single tab trigger.
type TabsTriggerProps struct {
	Value    string
	Disabled bool
	Render   func(active, hovered, pressed bool) *ui.Node
}

// TabsTrigger binds selection state, interaction state and accessibility role
// for a single tab trigger, delegating visuals to Render.
func TabsTrigger(p TabsTriggerProps) *ui.Node {
	return ui.Use(tabsTrigger, p)
}

func tabsTrigger(p TabsTriggerProps) *ui.Node {
	ctx := UseTabs()
	hovered, pressed, ia := ui.UseInteraction()
	active := ctx.Value == p.Value

	var content *ui.Node
	if p.Render != nil {
		content = p.Render(active, hovered && !p.Disabled, pressed && !p.Disabled)
	}
	attrs := []*ui.Node{
		ui.Disabled(p.Disabled),
		ui.AccessibilityRoleOf(ui.AccessibilityRadioButton),
		ui.AccessibilitySelected(active),
	}
	if !p.Disabled {
		attrs = append(attrs, ui.OnClick(func() {
			if ctx.SetValue != nil {
				ctx.SetValue(p.Value)
			}
		}), ia)
	}
	if content != nil {
		attrs = append(attrs, content)
	}
	return ui.Button(attrs...)
}

// TabsContent renders children only when the enclosing TabsRoot value matches.
func TabsContent(value string, children ...*ui.Node) *ui.Node {
	return ui.Use(tabsContent, tabsContentProps{value: value, children: children})
}

type tabsContentProps struct {
	value    string
	children []*ui.Node
}

func tabsContent(p tabsContentProps) *ui.Node {
	ctx := UseTabs()
	if ctx.Value != p.value {
		return nil
	}
	return ui.Fragment(p.children...)
}
