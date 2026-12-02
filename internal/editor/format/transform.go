package format

import (
	"time"

	"github.com/egoist/mygo/ui"

	"myjson/internal/component"
	"myjson/internal/locales"
)

// transform 异步处理当前文档快照，并在完成后通知界面刷新。
func (e *FormatEditor) transform(transform func(string) (string, error), policy OutputPolicy) {
	if e.Loading() || e.Filtering() {
		return
	}
	snapshot := e.Buffer.Snapshot()
	indexPaths := e.showJSONPath
	reusePath := e.version == snapshot.Version() && e.path.checked
	results := make(chan transformResult, 1)
	wake := e.Invalidate
	e.pendingTransform = results
	e.transformPolling = wake == nil

	go func() {
		prepared, err := prepareTransform(snapshot, transform, policy, indexPaths, reusePath)
		results <- transformResult{PreparedTransform: prepared, err: err}

		if wake != nil {
			wake()
		}
	}()
}

// refreshTransform 仅应用版本匹配的异步结果，并报告处理错误。
func (e *FormatEditor) refreshTransform(c *ui.Context) {
	select {
	case r := <-e.pendingTransform:
		e.pendingTransform = nil
		e.transformPolling = false
		c.Invalidate()
		if r.Version == e.Buffer.Version() {
			if r.err != nil {
				e.ApplyDiagnostics(r.Version, r.Diagnostics)
				message := r.err.Error()
				if len(r.Diagnostics) != 0 {
					d := r.Diagnostics[0]
					message = locales.JsonErrorLocation(d.Line, d.Column, d.Detail)
				}
				c.AddToast(ui.Toast{Title: message, Type: component.ToastError})
			} else {
				e.ApplyTransform(r.PreparedTransform)
				e.focus.Focus()
			}
		}
	default:
		if e.pendingTransform != nil && e.transformPolling {
			c.After(16 * time.Millisecond)
		}
	}
}

// ApplyTransform 在 UI 线程提交版本匹配的结果，并同步诊断和位置。
// 多文档宿主须先检查所有文档的版本和错误，再提交任一文档。
func (e *FormatEditor) ApplyTransform(result PreparedTransform) bool {
	if result.Version != e.Buffer.Version() {
		return false
	}
	if result.Changed {
		e.Buffer.Set(result.Text)
		e.Select(0, 0)
		e.ScrollTo(0)
	}
	e.ApplyDiagnostics(e.Buffer.Version(), result.Diagnostics)
	if result.path.checked && e.showJSONPath {
		e.path = result.path
	}
	return true
}
