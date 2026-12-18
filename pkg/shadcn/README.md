# tenon/pkg/shadcn

A [shadcn/ui](https://ui.shadcn.com)-style component library for [tenon/pkg/ui](../ui). Each component is a base `ui` primitive restyled with theme tokens (`ui.UseTheme`) and interaction state (`ui.UseInteraction`). shadcn components **mix freely with base `ui` nodes**.

## Usage

Wrap your app in `ui.ThemeProvider` (light/dark) so components pick up tokens:

```go
ui.ThemeProvider(ui.LightTheme,
    shadcn.Card(
        shadcn.CardHeader(shadcn.CardTitle("Sign in")),
        shadcn.CardContent(
            shadcn.Label("Email"),
            shadcn.Input(shadcn.InputProps{Value: email, OnChange: setEmail}),
        ),
        shadcn.CardFooter(
            shadcn.Button(shadcn.ButtonProps{OnClick: submit}, ui.Text("Continue")),
        ),
    ),
)
```

## Components

For reactive data, pass a `value.Bind[string]` directly to `TextField(name)`; edits and external `name.Set(...)` calls synchronize automatically. `InputProps.Bind` and `TextareaProps.Bind` expose the same behavior. `Label` and `TextButton` accept strings or `value.Value[string]`. See [`pkg/value`](../value) for extensible sources and validation/change hooks.

For common text-only controls, `TextField(value, onChange).Placeholder("Email")` and `TextButton("Continue", submit)` reduce props boilerplate. They return ordinary `*ui.Node` values and support fluent layout/style modifiers. Use the original props constructors for variants, icon content, sizes, or disabled appearance.

| Component | Notes |
|---|---|
| `Button` | 6 variants (Default/Secondary/Destructive/Outline/Ghost/Link), 4 sizes; hover + press feedback |
| `Badge` | Default/Secondary/Destructive/Outline |
| `Card` | + `CardHeader`/`CardTitle`/`CardDescription`/`CardContent`/`CardFooter` |
| `Input` | controlled text field |
| `Label` | form label |
| `Checkbox` | controlled |
| `Switch` | controlled, immediate checked-state feedback |
| `RadioGroup` | controlled, from `Options []string` |
| `Slider` | controlled, draggable, track click and keyboard navigation with optional `Step` |
| `Progress` | 0..1 |
| `Separator` | horizontal/vertical |
| `Skeleton` | pulsing placeholder |
| `Avatar` | initials |
| `Alert` | Default/Destructive + `AlertTitle`/`AlertDescription` |
| `Tabs` | segmented tab bar |
| `Toggle` | pressable toggle |
| `Dialog` | Portal modal + `DialogTitle`/`DialogDescription`, enter/exit transition |
| `Textarea` | multi-line input (wrapping, Enter=newline, grows) |
| `Popover` | anchored floating panel, click-outside to close |
| `Tooltip` | hover-anchored label above the trigger |
| `DropdownMenu` | anchored menu (`[]MenuItem`) |
| `Select` | anchored options dropdown (controlled value), selected checkmark, scrollable long lists |
| `Combobox` | searchable dropdown: type-to-filter options + check on selected (Select × Command) |
| `Table` | `TableRow`/`TableHead`/`TableCell` (equal columns) |
| `Accordion` | collapsible sections, single-open, height animation |
| `Toast` / `Toaster` | global notifications, auto-dismiss (mount `Toaster()` at root, call `Toast(...)` anywhere) |
| `Sheet` | edge drawer (left/right), slide-in transition |
| `Command` | command palette: search input + filtered list |
| `Calendar` | month date picker (prev/next, select) |
| `NavigationMenu` | horizontal nav bar with dropdowns |
| `Breadcrumb` | path navigation |
| `Pagination` | page numbers + prev/next |
| `Collapsible` | single collapsible, height animation |
| `ToggleGroup` | single-select segmented group |
| `AspectRatio` | fixed-ratio container |
| `ScrollArea` | fixed-height scroll region |
| `HoverCard` | hover-triggered info card (stays open over the card) |
| `Carousel` | sliding slideshow with prev/next + dots |
| `Resizable` | two panels + draggable divider |
| `BarChart` / `LineChart` / `PieChart` | theme-aware native vector charts |
| `AlertDialog` | confirmation dialog with cancel/action callbacks |
| `Drawer` | bottom drawer with focus trap and transition |
| `ButtonGroup` | connected segmented buttons |
| `InputGroup` / `InputOTP` | adorned input and segmented numeric code input with disabled support |
| `Field` / `Form` | descriptions, validation and structured submission |
| `Item` / `Empty` / `Kbd` | list item, empty state and keyboard-key primitives |
| `Typography` | headings, body, lead, muted, blockquote and inline code |
| `Sidebar` | collapsible grouped application navigation |
| `Spinner` | animated loading indicator |
| `DataTable` | search, sorting and pagination |
| `ContextMenu` | application-level right-click menu |

Controlled components take value in / `OnChange` out — hold the state with `ui.UseState`.

`Button`, `Input`, `Textarea`, `Checkbox`, and `Switch` accept `Disabled: true`: they render at reduced opacity, skip keyboard focus, and block activation or editing, including IME and paste. Clicking a disabled control does not activate an enclosing clickable container. `TextareaProps.Disabled` follows the same behavior as `InputProps.Disabled`.

See `example/accordion` for a full showcase — a shadcn/ui docs-page re-creation (with a light/dark toggle).

Anchored overlays (`Popover`/`DropdownMenu`/`Select`/`Combobox`/`DatePicker`) use `ui.UseMeasure()` to position a `ui.Portal` panel at the trigger. Panels flip above when needed, stay inside the viewport with an 8px inset, and scroll when their content is too tall. Position and size update when the window resizes; `ContextMenu` shares the same viewport constraints. `Tooltip` measures its text, wraps within the viewport, and flips below top-edge triggers. `HoverCard` uses the same placement and a 120ms exit transition so the pointer can cross the gap into the card. `Textarea` uses the base `ui.Multiline()` input. `Accordion` measures content height (`UseMeasure`) and animates it with `UseTween`.

`Sheet` slides via `UseTransition` + `TranslateXY`; `Command` filters items by the search query; `Calendar` uses Go `time` for the month grid; `NavigationMenu` reuses `DropdownMenu` per item. All overlays (Dialog/Sheet/Command/Popover/Select/DropdownMenu) close on **Escape** (base `ui.UseEscape`, topmost-first).

## Coverage

59 documented component entries across form / display / feedback / navigation / overlay / data, plus composition helpers — all on the same theme + interaction + measure + animation foundation. Every documented component fixture is mounted and closed through the real Fiber/layout lifecycle in `TestAllComponentsMountAndClose`; key controls additionally have dedicated interaction, disabled and semantic tests. `example/catalog` contains the expanded interactive catalog, while `example/docs` implements the searchable documentation application itself in Tenon.
