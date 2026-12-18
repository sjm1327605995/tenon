package shadcn

import (
	"fmt"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
	values "github.com/sjm1327605995/tenon/pkg/value"
)

// TextButton 是默认变体的纯文字按钮。需要变体、尺寸、禁用外观或图标时使用 ButtonProps。
func TextButton(text any, onClick func()) *ui.Node {
	return Button(ButtonProps{OnClick: onClick}, ui.Text(text))
}

// OutlineButton 是轮廓变体的纯文字按钮简写。
func OutlineButton(text any, onClick func()) *ui.Node {
	return Button(ButtonProps{Variant: Outline, OnClick: onClick}, ui.Text(text))
}

// SecondaryButton 是次要变体的纯文字按钮简写。
func SecondaryButton(text any, onClick func()) *ui.Node {
	return Button(ButtonProps{Variant: Secondary, OnClick: onClick}, ui.Text(text))
}

// GhostButton 是透明幽灵变体的纯文字按钮简写。
func GhostButton(text any, onClick func()) *ui.Node {
	return Button(ButtonProps{Variant: Ghost, OnClick: onClick}, ui.Text(text))
}

// DestructiveButton 是危险操作变体的纯文字按钮简写。
func DestructiveButton(text any, onClick func()) *ui.Node {
	return Button(ButtonProps{Variant: Destructive, OnClick: onClick}, ui.Text(text))
}

// FormInput 将 ui.FormState 字段一步绑定到带标签和错误提示的 shadcn.Field + Input。
func FormInput(form *ui.FormState, name, label, placeholder string) *ui.Node {
	return Field(FieldProps{Label: label, Error: form.Error(name)},
		Input(InputProps{
			Value:       form.Value(name),
			Placeholder: placeholder,
			OnChange:    form.OnChange(name),
			OnBlur:      form.OnBlur(name),
		}),
	)
}

// TextField accepts a Bind[string] directly, or a legacy string plus callback.
// With a Bind, UI edits and programmatic Set calls synchronize automatically.
func TextField(source any, onChange ...func(string)) *ui.Node {
	if len(onChange) > 1 {
		panic("shadcn.TextField: at most one change callback is allowed")
	}
	var observer func(string)
	if len(onChange) == 1 {
		observer = onChange[0]
	}
	switch value := source.(type) {
	case values.Bind[string]:
		return Input(InputProps{Bind: value, OnChange: observer})
	case string:
		return Input(InputProps{Value: value, OnChange: observer})
	default:
		panic(fmt.Sprintf("shadcn.TextField: expected string or value.Bind[string], got %T", source))
	}
}
