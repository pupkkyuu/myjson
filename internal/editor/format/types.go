package format

import (
	"strings"

	"github.com/egoist/mygo/ui"
	mygoeditor "github.com/egoist/mygo/ui/editor"

	"myjson/internal/editor"
	"myjson/internal/locales"
	"myjson/pkg/json"
)

type FormatEditor struct {
	id    string
	title string
	focus ui.Handle
	mygoeditor.State
	theme  editor.ThemeCache
	filter *editor.JSONPathFind

	pendingTransform chan transformResult
	transformPolling bool
	backgroundCalculation
	showJSONPath   bool
	breadcrumbPath string

	Invalidate func()
}

type transformResult struct {
	PreparedTransform
	err error
}

type PreparedTransform struct {
	Version     uint64
	Text        string
	Changed     bool
	Diagnostics []json.Diagnostic
	path        documentPath
}

var _ editor.Editor = (*FormatEditor)(nil)

func NewFormatEditor(id string, content string, preferences ...editor.Preferences) *FormatEditor {
	p := editor.DefaultPreferences()
	if len(preferences) != 0 {
		p = preferences[0]
	}
	return newFormatEditor(id, content, p, true)
}

// NewComparisonInput creates a JSON input pane for a comparison tab.
func NewComparisonInput(id, content string, p editor.Preferences) *FormatEditor {
	return newFormatEditor(id, content, p, false)
}

func newFormatEditor(id, content string, p editor.Preferences, enableJSONPath bool) *FormatEditor {
	buffer := mygoeditor.NewBuffer(content)
	buffer.SetLanguage(mygoeditor.LanguageFor("document.json"))
	e := &FormatEditor{
		id:    id,
		title: locales.FormatTabTitle(strings.TrimPrefix(id, "editor-")),
		backgroundCalculation: backgroundCalculation{
			diagnosticResult: make(chan diagnosticsResult, 1),
			version:          buffer.Version(),
		},
		Buffer:        buffer,
		Label:         locales.EditorLabel(),
		Placeholder:   locales.EditorPlaceholder(),
		NoActiveLine:  true,
		Bindings:      []mygoeditor.Binding{{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF, Command: mygoeditor.NoCommand}},
		RenderFindBar: editor.RenderFindBar,
	}
	if enableJSONPath {
		e.filter = editor.NewJSONPathFind(buffer)
		e.RenderFindBar = e.filter.RenderFindBar
	}
	e.ApplyPreferences(p)
	e.SoftWrap = p.DefaultWrap

	return e
}

func (e *FormatEditor) ApplyPreferences(p editor.Preferences) {
	p.Apply(&e.State)
	e.showJSONPath = e.filter != nil && p.ShowJSONPath
	if !e.showJSONPath && e.path.index != nil {
		e.path = documentPath{}
	}
}

func (e *FormatEditor) ID() string {
	return e.id
}

func (e *FormatEditor) Title() string {
	return e.title
}
