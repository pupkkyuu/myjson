package format

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	mygoeditor "github.com/egoist/mygo/ui/editor"

	"myjson/internal/editor"
	"myjson/pkg/json"
)

type backgroundCalculation struct {
	version                uint64
	revision               uint64
	deadline               time.Time
	diagnosticsInitialized bool
	diagnosing             bool
	backgroundPolling      bool
	cancelAnalysis         context.CancelFunc
	diagnosticResult       chan diagnosticsResult
	path                   documentPath
}

type diagnosticsResult struct {
	version    uint64
	revision   uint64
	diagnostic []mygoeditor.Diagnostic
	path       documentPath
}

type documentPath struct {
	index      *json.PathIndex
	checked    bool
	cursor     int
	node       int
	expression string
	segments   []string
}

func (p *documentPath) locate(cursor int) {
	if p.segments != nil && p.cursor == cursor {
		return
	}
	p.cursor = cursor
	node := p.index.NodeAt(cursor)
	if p.segments != nil && p.node == node {
		return
	}
	p.node = node
	p.segments = p.index.Segments(node)
	p.expression = strings.Join(p.segments, "")
}

func (e *FormatEditor) refreshBackground(c *ui.Context, includePath bool) {
	version := e.Buffer.Version()
	if !e.diagnosticsInitialized || e.version != version {
		if e.cancelAnalysis != nil {
			e.cancelAnalysis()
		}
		e.diagnosticsInitialized = true
		e.version = version
		e.path = documentPath{}
		e.SetDiagnostics(version, nil)
		e.deadline = time.Time{}
		if e.Buffer.Len() != 0 {
			e.deadline = c.Now().Add(300 * time.Millisecond)
		}
	}

	select {
	case r := <-e.diagnosticResult:
		e.diagnosing = false
		e.backgroundPolling = false
		e.cancelAnalysis = nil
		if r.version == version && r.revision == e.revision {
			e.SetDiagnostics(version, r.diagnostic)
			e.deadline = time.Time{}
			if len(r.diagnostic) != 0 {
				e.path = documentPath{checked: true}
			} else if r.path.checked && (e.showJSONPath || r.path.index == nil) {
				e.path = r.path
			}
		}
	default:
	}

	if e.diagnosing {
		if e.backgroundPolling {
			c.After(16 * time.Millisecond)
		}
		return
	}
	if !e.deadline.IsZero() {
		if wait := e.deadline.Sub(c.Now()); wait > 0 {
			c.After(wait)
		} else {
			e.deadline = time.Time{}
			e.calculateDocument(c, includePath)
		}
		return
	}
	if includePath && !e.path.checked && e.Buffer.Len() != 0 {
		e.calculateDocument(c, true)
	}
}

func (e *FormatEditor) calculateDocument(c *ui.Context, includePath bool) {
	snapshot := e.Buffer.Snapshot()
	version, revision := e.version, e.revision
	results, wake := e.diagnosticResult, e.Invalidate
	ctx, cancel := context.WithCancel(context.Background())
	e.cancelAnalysis = cancel
	e.diagnosing, e.backgroundPolling = true, wake == nil
	if e.backgroundPolling {
		c.After(16 * time.Millisecond)
	}
	go func() {
		defer cancel()
		result := diagnosticsResult{version: version, revision: revision}
		if includePath {
			index, diagnostics := json.IndexPathsContext(ctx, editor.SnapshotBytes(snapshot))
			result.path = documentPath{index: index, checked: true}
			result.diagnostic = editor.Diagnostics(diagnostics)
		} else {
			result.diagnostic = e.diagnose(snapshot)
		}
		results <- result
		if wake != nil {
			wake()
		}
	}()
}

// ApplyDiagnostics 提交变换提供的诊断，丢弃同一文档上更早启动的后台结果。
func (e *FormatEditor) ApplyDiagnostics(version uint64, diagnostics []json.Diagnostic) {
	if version != e.Buffer.Version() {
		return
	}
	if e.version != version {
		e.path = documentPath{}
	}
	if len(diagnostics) != 0 {
		e.path = documentPath{checked: true}
	}
	if e.cancelAnalysis != nil {
		e.cancelAnalysis()
	}
	e.revision++
	e.diagnosticsInitialized = true
	e.version = version
	e.deadline = time.Time{}
	e.SetDiagnostics(version, editor.Diagnostics(diagnostics))
}

func (e *FormatEditor) diagnose(snapshot mygoeditor.Snapshot) []mygoeditor.Diagnostic {
	return editor.Diagnostics(json.ValidateBytes(editor.SnapshotBytes(snapshot)))
}
