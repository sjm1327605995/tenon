package main

import (
	"strings"
	"testing"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

func TestSharedComponentCatalog(t *testing.T) {
	if len(docComponents) < 50 {
		t.Fatalf("component documents = %d", len(docComponents))
	}
	for _, component := range docComponents {
		if component.Name == "" || component.Description == "" || !strings.Contains(component.Code, component.Name) && component.Name != "Toast" && component.Name != "Typography" {
			t.Fatalf("incomplete component document: %+v", component)
		}
	}
}

func TestDocsApplicationNavigationThemeAndSearch(t *testing.T) {
	app := &docsApp{}
	h := ui.Mount(ui.Render(app), 1280, 900)
	defer h.Close()
	if !h.Root().ByText("让布局与渲染各就其位。").Exists() {
		t.Fatal("Tenon home page did not render")
	}
	code := h.Root().Find(func(q *ui.Query) bool { return strings.HasPrefix(q.AllText(), "func Profile()") })
	if !code.Exists() || code.Bounds().X+code.Bounds().W > 1280 {
		t.Fatalf("hero code overflows viewport: %+v", code.Bounds())
	}
	h.Root().ByText("明暗主题").Click()
	if !app.dark {
		t.Fatal("theme toggle did not update application state")
	}
	h.Root().ByText("组件").Click()
	h.Root().ByPlaceholder("搜索组件…").SetValue("Sidebar")
	h.Root().ByText("Sidebar").Click()
	if app.page != "components" || app.selected != "Sidebar" {
		t.Fatalf("component navigation = %q / %q", app.page, app.selected)
	}
	h.Root().ByText("图标").Click()
	h.Root().ByPlaceholder("搜索 house、arrow、chart…").SetValue("rocket")
	if app.page != "icons" || !h.Root().ByText("rocket").Exists() {
		t.Fatal("icon search did not render matching Tenon icons")
	}
	h.Root().ByText("Yoga CSS").Click()
	if app.page != "layout" || !h.Root().ByText("真实 Yoga playground").Exists() {
		t.Fatal("Yoga documentation did not render its live Tenon playground")
	}
	if !h.Root().ByText("row").Click() || len(h.Overlays()) == 0 {
		t.Fatal("playground direction select did not open")
	}
	if !h.Overlays()[0].ByText("column").Click() || app.playDirection != "column" || len(h.Overlays()) != 0 {
		t.Fatal("playground direction selection did not update and close")
	}
	switchFound := false
	for _, node := range h.AccessibilitySnapshot() {
		if node.Role == ui.AccessibilitySwitch {
			switchFound = true
			if !h.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2) || !app.playWrap {
				t.Fatal("playground switch did not update wrapping state")
			}
		}
	}
	if !switchFound {
		t.Fatal("playground switch semantics were not found")
	}
	gap := h.Root().ByText("gap 12").Bounds()
	thumb := h.Root().Find(func(q *ui.Query) bool {
		b := q.Bounds()
		return b.W == 18 && b.H == 18 && b.Y >= gap.Y && b.Y <= gap.Y+40
	})
	if !thumb.Exists() || !thumb.Drag(55, 0) || app.playGap == 12 {
		t.Fatalf("playground slider did not update gap: %v", app.playGap)
	}
}

func TestDocsHomeNarrowViewportDoesNotClipContent(t *testing.T) {
	h := ui.Mount(ui.Render(&docsApp{}), 463, 760)
	defer h.Close()
	for _, text := range []string{"让布局与渲染各就其位。", "统一生命周期渲染端"} {
		bounds := h.Root().ByText(text).Bounds()
		if bounds.X < 0 || bounds.X+bounds.W > 463 {
			t.Fatalf("%q clipped at %+v", text, bounds)
		}
	}
	code := h.Root().Find(func(q *ui.Query) bool { return strings.HasPrefix(q.AllText(), "func Profile()") })
	if !code.Exists() || code.Bounds().X+code.Bounds().W > 463 {
		t.Fatalf("narrow hero code clipped: %+v", code.Bounds())
	}
	if h.Root().ByText("GitHub ↗").Exists() {
		t.Fatal("narrow header kept the overflowing GitHub action")
	}
}

func TestIconFilterIsBounded(t *testing.T) {
	if got := filteredIcons(""); len(got) != 96 {
		t.Fatalf("unfiltered icon render count = %d, want 96", len(got))
	}
	if got := filteredIcons("definitely-not-an-icon"); len(got) != 0 {
		t.Fatalf("unexpected icons: %v", got)
	}
}

func TestAllDocsComponentsHaveRealPreviews(t *testing.T) {
	for _, component := range docComponents {
		app := &docsApp{page: "components", selected: component.Name}
		h := ui.Mount(ui.Render(app), 1280, 900)
		if h.Root().ByText(component.Name + " 使用同一组件生命周期").Exists() {
			h.Close()
			t.Fatalf("component %q fell back to placeholder preview", component.Name)
		}
		h.Close()
	}
}

func TestDocsAppFromEnv(t *testing.T) {
	t.Setenv("TENON_DOCS_DARK", "1")
	t.Setenv("TENON_DOCS_PAGE", "components")
	t.Setenv("TENON_DOCS_COMPONENT", "Tabs")
	app := newDocsAppFromEnv()
	if !app.dark || app.page != "components" || app.selected != "Tabs" {
		t.Fatalf("newDocsAppFromEnv() = dark:%v page:%q selected:%q", app.dark, app.page, app.selected)
	}
}

func TestDocsGlobalCommandShortcut(t *testing.T) {
	app := &docsApp{}
	h := ui.Mount(ui.Render(app), 1280, 900)
	defer h.Close()

	if len(h.Overlays()) != 0 {
		t.Fatal("command palette should start closed")
	}
	h.Shortcut(ui.ModShortcut, ui.KeyK)
	if !app.globalCommand || len(h.Overlays()) == 0 {
		t.Fatal("Ctrl+K did not open global command palette")
	}
	h.Overlays()[0].ByKind("input").SetValue("Tabs")
	if !h.Overlays()[0].ByText("Tabs").Click() {
		t.Fatal("failed to select Tabs from global command palette")
	}
	if app.globalCommand || app.page != "components" || app.selected != "Tabs" {
		t.Fatalf("command palette navigation failed: open=%v page=%q selected=%q", app.globalCommand, app.page, app.selected)
	}
}
