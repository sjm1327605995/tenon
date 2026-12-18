package primitives

import ui "github.com/sjm1327605995/tenon/pkg/ui"

// AccordionMode selects single-open or multi-open behavior.
type AccordionMode int

const (
	AccordionSingle AccordionMode = iota
	AccordionMultiple
)

// AccordionContextValue is shared between AccordionRoot and AccordionItem.
type AccordionContextValue struct {
	IsOpen func(value string) bool
	Toggle func(value string)
}

// AccordionItemContextValue exposes the current item's value and open state.
type AccordionItemContextValue struct {
	Value  string
	Open   bool
	Toggle func()
}

var (
	accordionContext     = ui.CreateContext(AccordionContextValue{})
	accordionItemContext = ui.CreateContext(AccordionItemContextValue{})
)

// UseAccordion reads the enclosing AccordionRoot state.
func UseAccordion() AccordionContextValue { return ui.UseContext(accordionContext) }

// UseAccordionItem reads the enclosing AccordionItem state.
func UseAccordionItem() AccordionItemContextValue { return ui.UseContext(accordionItemContext) }

// AccordionRootProps configures a headless compound Accordion.
type AccordionRootProps struct {
	Mode         AccordionMode
	Value        string // non-empty => controlled (single mode)
	DefaultValue string // initial open item in single mode
	Collapsible  bool   // allow closing the active item in single mode
	OnChange     func(string)
	Style        []ui.StyleOpt
	children     []*ui.Node
}

// AccordionRoot manages accordion open state and vertical arrow navigation.
func AccordionRoot(p AccordionRootProps, children ...*ui.Node) *ui.Node {
	p.children = children
	return ui.Use(accordionRoot, p)
}

func accordionRoot(p AccordionRootProps) *ui.Node {
	singleVal, setSingle := UseControllableString(p.Value, p.DefaultValue, p.OnChange)
	multiState, setMulti := ui.UseState(map[string]bool{})

	var ctx AccordionContextValue
	if p.Mode == AccordionMultiple {
		ctx = AccordionContextValue{
			IsOpen: func(v string) bool { return multiState[v] },
			Toggle: func(v string) {
				next := make(map[string]bool, len(multiState)+1)
				for k, open := range multiState {
					if open {
						next[k] = true
					}
				}
				if next[v] {
					delete(next, v)
				} else {
					next[v] = true
				}
				setMulti(next)
			},
		}
	} else {
		ctx = AccordionContextValue{
			IsOpen: func(v string) bool { return v != "" && singleVal == v },
			Toggle: func(v string) {
				if singleVal == v {
					if p.Collapsible {
						setSingle("")
					}
					return
				}
				setSingle(v)
			},
		}
	}

	nodes := make([]*ui.Node, 0, len(p.children)+2)
	if len(p.Style) > 0 {
		nodes = append(nodes, ui.Style(p.Style...))
	} else {
		nodes = append(nodes, ui.Style(ui.Column))
	}
	nodes = append(nodes, ui.ArrowNav(ui.NavVertical))
	nodes = append(nodes, p.children...)
	return accordionContext.Provider(ctx, ui.Div(nodes...))
}

type accordionItemProps struct {
	value    string
	children []*ui.Node
}

// AccordionItem binds an item value to its enclosing AccordionRoot.
func AccordionItem(value string, children ...*ui.Node) *ui.Node {
	return ui.Use(accordionItem, accordionItemProps{value: value, children: children})
}

func accordionItem(p accordionItemProps) *ui.Node {
	acc := UseAccordion()
	open := false
	if acc.IsOpen != nil {
		open = acc.IsOpen(p.value)
	}
	itemCtx := AccordionItemContextValue{
		Value: p.value,
		Open:  open,
		Toggle: func() {
			if acc.Toggle != nil {
				acc.Toggle(p.value)
			}
		},
	}
	return accordionItemContext.Provider(itemCtx, ui.Fragment(p.children...))
}
