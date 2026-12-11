// Package icons provides the complete Lucide catalog as Tenon SVG path data.
package icons

import (
	"fmt"
	"sort"
	"sync"

	ui "github.com/sjm1327605995/tenon/pkg/ui"
)

// Path returns the 24×24 stroke path for a kebab-case Lucide name.
func Path(name string) (string, bool) {
	path, ok := lucidePaths[name]
	return path, ok
}

// MustPath returns a path or panics when the name is not in the pinned catalog.
func MustPath(name string) string {
	path, ok := Path(name)
	if !ok {
		panic(fmt.Sprintf("icons: unknown Lucide icon %q", name))
	}
	return path
}

// Icon creates a Tenon icon without manually copying SVG path data.
func Icon(name string, size float32, opts ...ui.StyleOpt) *ui.Node {
	return ui.Icon(MustPath(name), size, opts...)
}

var namesOnce = sync.OnceValue(func() []string {
	names := make([]string, 0, len(lucidePaths))
	for name := range lucidePaths {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
})

// Names returns a sorted copy of the catalog names.
func Names() []string { return append([]string(nil), namesOnce()...) }

// Count returns the number of icons in the pinned catalog.
func Count() int { return len(lucidePaths) }
