package format

import (
	"strings"

	mygoeditor "github.com/egoist/mygo/ui/editor"

	"myjson/pkg/json"
)

func (e *FormatEditor) Format() {
	indent := strings.Repeat(" ", max(1, e.TabSize))
	e.transform(SkipBlank(func(source string) (string, error) { return json.FormatWithIndent(source, indent) }), ValidJSONOutput)
}

func (e *FormatEditor) Compact() {
	e.transform(SkipBlank(json.Compact), ValidJSONOutput)
}

func (e *FormatEditor) Escape() {
	e.transform(json.Escape, ValidJSONOutput)
}

func (e *FormatEditor) Unescape() {
	e.transform(json.Unescape, ValidateOutput)
}

func (e *FormatEditor) SortFields() {
	indent := strings.Repeat(" ", max(1, e.TabSize))
	e.transform(SkipBlank(func(source string) (string, error) { return json.SortFieldsWithIndent(source, indent) }), ValidJSONOutput)
}

func (e *FormatEditor) FoldAll() {
	e.fold(mygoeditor.FoldAll)
}

func (e *FormatEditor) UnfoldAll() {
	e.fold(mygoeditor.UnfoldAll)
}

func (e *FormatEditor) fold(command mygoeditor.Command) {
	if e.Filtering() {
		if view := e.filter.Result(); view != nil {
			view.Run(command)
		}
		return
	}
	e.Run(command)
	e.focus.Focus()
}

func (e *FormatEditor) Focus() {
	if e.Filtering() {
		e.filter.Focus()
	} else {
		e.focus.Focus()
	}
}

func (e *FormatEditor) ToggleWrap() {
	e.SoftWrap = !e.SoftWrap
	if !e.Filtering() {
		e.focus.Focus()
	}
}

func (e *FormatEditor) WrapEnabled() bool {
	return e.SoftWrap
}

func (e *FormatEditor) Search() {
	if e.Filtering() {
		e.filter.Focus()
		return
	}
	e.Run(mygoeditor.Find)
}

func (e *FormatEditor) Filtering() bool { return e.filter != nil && e.filter.Open() }

func (e *FormatEditor) CopyEnabled() bool {
	return true
}

func (e *FormatEditor) CopyAll(writeClipboard func(string)) {
	if e.filter != nil {
		if view := e.filter.Result(); view != nil {
			writeClipboard(view.Buffer.String())
			return
		}
	}
	writeClipboard(e.Buffer.String())
	if !e.Filtering() {
		e.focus.Focus()
	}
}

func (e *FormatEditor) Clear() {
	if e.Filtering() {
		return
	}
	e.pendingTransform = nil
	e.transformPolling = false
	if e.Buffer.Len() != 0 {
		e.Buffer.Set("")
	}
	e.State.Select(0, 0)
	e.ScrollTo(0)
	e.focus.Focus()
}

// CancelFocus 撤销尚未执行的聚焦请求。
func (e *FormatEditor) CancelFocus() {
	e.focus.CancelFocus()
	if e.filter != nil {
		e.filter.CancelFocus()
	}
}

func (e *FormatEditor) Loading() bool { return e.pendingTransform != nil }
