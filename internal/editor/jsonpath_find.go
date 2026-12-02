package editor

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	mygoeditor "github.com/egoist/mygo/ui/editor"
	"github.com/ohler55/ojg/jp"

	"myjson/internal/locales"
	"myjson/pkg/json"
)

type JSONPathFind struct {
	document       jsonPathDocument
	open           bool
	query          string
	queryFocus     ui.Handle
	focusTextQuery bool

	request   jsonPathRequest
	deadline  time.Time
	immediate bool
	pending   chan jsonPathResult
	cancel    context.CancelFunc
	result    jsonPathResult
	view      mygoeditor.State
}

type jsonPathDocument struct {
	buffer *mygoeditor.Buffer

	// Only the single pending worker reads and writes the parsed document.
	version uint64
	decoded bool
	value   any
	err     error
}

type jsonPathRequest struct {
	version uint64
	query   string
}

type jsonPathResult struct {
	request jsonPathRequest
	buffer  *mygoeditor.Buffer
	count   int
	err     error
}

func NewJSONPathFind(buffer *mygoeditor.Buffer) *JSONPathFind {
	return &JSONPathFind{document: jsonPathDocument{buffer: buffer}}
}

func (s *JSONPathFind) Open() bool   { return s.open }
func (s *JSONPathFind) Focus()       { s.queryFocus.SelectAll() }
func (s *JSONPathFind) CancelFocus() { s.queryFocus.CancelFocus() }

// Start 打开 JSONPath 查找并聚焦已填入的查询。
func (s *JSONPathFind) Start(query string) {
	s.open = true
	s.query = query
	s.immediate = true
	s.Focus()
}

func (s *JSONPathFind) RenderFindBar(c *ui.Context, bar ui.Element, f *mygoeditor.FindBar) {
	if s.open {
		f.Close()
		bar.Hidden(true)
		return
	}
	focus := s.focusTextQuery
	s.focusTextQuery = false
	renderFindBar(c, bar, f, focus, func() {
		f.Close()
		s.Start(s.query)
		c.Invalidate()
	})
}

// Result 返回当前查询对应的只读编辑器。
func (s *JSONPathFind) Result() *mygoeditor.State {
	if s.open && s.view.Buffer != nil && s.result.request == s.currentRequest() {
		return &s.view
	}
	return nil
}

// View 在同一编辑区显示筛选结果和查找栏，出错或等待时显示原文。
func (s *JSONPathFind) View(c *ui.Context, pane ui.Element, appearance *mygoeditor.State, source func() ui.Element, exit func(bool)) {
	t := c.Theme()
	tx := locales.In(c.Locale())
	bar := ui.Box(c.Key("jsonpath-find")).Absolute().Top(t.Space(1)).ZIndex(1).
		Role(ui.RoleToolbar).Label(tx.FindQuery())
	styleFindBar(c, bar)
	bar.Children(func() {
		if findField(c, &s.query, "JSONPath").FillWidth().Bind(&s.queryFocus).Changed() {
			c.Invalidate()
		}
		ui.Row(c.Key("options")).FillWidth().Gap(t.Space(0.5)).AlignItems(ui.Center).Children(func() {
			enabled := true
			if findToggle(c, &enabled, "$", tx.FindJSONPath()).Changed() {
				s.close(c, true, exit)
			}
			status := findStatus(c, s.status(tx))
			if s.result.request == s.currentRequest() && s.result.err != nil {
				status.TextColor(t.Danger).Tooltip(s.result.err.Error())
			}
			if findButton(c, "✕", tx.FindClose()).Clicked() {
				s.close(c, false, exit)
			}
		})
	})
	bar.Hidden(!s.open)
	if view := s.Result(); view != nil {
		view.Theme = appearance.Theme
		view.Font = appearance.Font
		view.LineHeight = appearance.LineHeight
		view.TabSize = appearance.TabSize
		view.SoftWrap = appearance.SoftWrap
		view.Whitespace = appearance.Whitespace
		view.NoIndentGuides = appearance.NoIndentGuides
		view.NoActiveLine = appearance.NoActiveLine
		mygoeditor.View(c.Key("jsonpath-result"), view).Fill()
	} else {
		source().IgnoreInput(s.open)
	}
	if s.open && pane.Shortcut(0, ui.KeyEscape) {
		s.close(c, false, exit)
	}
	if s.open && pane.Shortcut(ui.Cmd, ui.KeyF) {
		s.Focus()
	}
}

func (s *JSONPathFind) close(c *ui.Context, returnToTextFind bool, exit func(bool)) {
	s.open = false
	s.result = jsonPathResult{}
	s.view = mygoeditor.State{}
	if s.cancel != nil {
		s.cancel()
	}
	s.CancelFocus()
	s.focusTextQuery = returnToTextFind
	exit(returnToTextFind)
	c.Invalidate()
}

func (s *JSONPathFind) currentRequest() jsonPathRequest {
	return jsonPathRequest{version: s.document.buffer.Version(), query: strings.TrimSpace(s.query)}
}

// Update debounces typing and keeps only the latest query while a worker runs.
func (s *JSONPathFind) Update(c *ui.Context) {
	if !s.open && s.pending == nil {
		return
	}
	request := s.currentRequest()
	if s.open && s.request != request {
		s.request = request
		s.result = jsonPathResult{}
		s.view = mygoeditor.State{}
		s.deadline = c.Now().Add(150 * time.Millisecond)
		if s.cancel != nil {
			s.cancel()
		}
	}
	if s.open && s.immediate {
		s.deadline = time.Time{}
		s.immediate = false
	}
	select {
	case result := <-s.pending:
		s.pending = nil
		s.cancel = nil
		if s.open && result.request == request && !errors.Is(result.err, context.Canceled) {
			s.result = result
			if result.buffer != nil {
				s.view = mygoeditor.State{
					Buffer: result.buffer, ReadOnly: true, Label: locales.In(c.Locale()).FindJSONPathResult(),
					Bindings: []mygoeditor.Binding{
						{Key: ui.KeyEscape, Command: mygoeditor.NoCommand},
						{Mods: ui.Cmd, Key: ui.KeyF, Command: mygoeditor.NoCommand},
						{Mods: ui.Cmd | ui.Alt, Key: ui.KeyF, Command: mygoeditor.NoCommand},
						{Mods: ui.Ctrl, Key: ui.KeyH, Command: mygoeditor.NoCommand},
					},
				}
			}
		}
	default:
	}
	if !s.open || request.query == "" || s.pending != nil || s.result.request == request {
		return
	}
	if wait := s.deadline.Sub(c.Now()); wait > 0 {
		c.After(wait)
		return
	}

	document := &s.document
	snapshot := document.buffer.Snapshot()
	if snapshot.Version() != request.version {
		c.Invalidate()
		return
	}
	done := make(chan jsonPathResult, 1)
	s.pending = done
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	services := c.Services()
	go func() {
		defer cancel()
		result := document.filter(ctx, snapshot, request)
		if ctx.Err() != nil {
			result = jsonPathResult{request: request, err: ctx.Err()}
		}
		done <- result
		services.Invalidate()
	}()
}

func (d *jsonPathDocument) filter(ctx context.Context, snapshot mygoeditor.Snapshot, request jsonPathRequest) jsonPathResult {
	result := jsonPathResult{request: request}
	path, err := jp.ParseString(request.query)
	if err != nil {
		result.err = err
		return result
	}
	if ctx.Err() != nil || d.buffer.Version() != request.version {
		result.err = context.Canceled
		return result
	}
	if !d.decoded || d.version != request.version {
		d.value, d.err = json.DecodeJSONPathDocument(SnapshotBytes(snapshot))
		d.version, d.decoded = request.version, true
	}
	if d.err != nil {
		result.err = d.err
		return result
	}
	if result.err = ctx.Err(); result.err != nil {
		return result
	}
	values := path.Get(d.value)
	if result.err = ctx.Err(); result.err != nil {
		return result
	}
	result.count = len(values)
	var value any = values
	switch result.count {
	case 0:
		value = []any{}
	case 1:
		value = values[0]
	}
	data, err := jsonv2.Marshal(value, jsonv2.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		result.err = err
		return result
	}
	if result.err = ctx.Err(); result.err != nil {
		return result
	}
	result.buffer = mygoeditor.NewBuffer(string(data))
	result.buffer.SetLanguage(mygoeditor.LanguageFor("document.json"))
	return result
}

func (s *JSONPathFind) status(tx locales.Messages) string {
	request := s.currentRequest()
	switch {
	case request.query == "":
		return ""
	case s.result.request != request:
		return tx.FindJSONPathSearching()
	case errors.Is(s.result.err, json.ErrJSONPathDocument):
		return tx.FindJSONPathInvalidDocument()
	case s.result.err != nil:
		return tx.FindJSONPathInvalidQuery()
	case s.result.count == 0:
		return tx.FindJSONPathNoResults()
	default:
		return tx.FindJSONPathMatches(s.result.count)
	}
}
