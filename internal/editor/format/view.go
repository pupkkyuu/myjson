package format

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	mygoeditor "github.com/egoist/mygo/ui/editor"

	"myjson/internal/component"
)

func (e *FormatEditor) View(c *ui.Context) {
	e.Update(c)
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyF) {
		e.Format()
	}
	if e.pendingTransform != nil && e.transformPolling {
		c.After(16 * time.Millisecond)
	}

	view := e.Render(c)
	component.Toasts(c, component.ToastOptions{Bottom: true}).
		Margin(0, 0, max(4, c.Theme().Space(2)), 0).
		AttachTo(view, ui.AnchorBottom, ui.AnchorBottom)
}

// Update 接收和调度当前输入区的后台计算。
func (e *FormatEditor) Update(c *ui.Context) {
	e.State.Theme = e.theme.Resolve(c.Theme())
	e.refreshTransform(c)
	e.refreshBackground(c, e.showJSONPath && !e.Filtering())
	if e.filter != nil {
		e.filter.Update(c)
	}
}

// Render 绘制输入区，快捷键和提示容器由宿主管理。
func (e *FormatEditor) Render(c *ui.Context) ui.Element {
	pane := ui.Box(c.Key("format-pane")).Fill().MinWidth(0).MinHeight(0)
	pane.Children(func() {
		source := func() ui.Element {
			return mygoeditor.View(c.Key("format-editor"), &e.State).Fill().Bind(&e.focus)
		}
		if e.Filtering() {
			e.breadcrumbPath = ""
			e.filter.View(c, pane, &e.State, source, func(returnToTextFind bool) {
				if returnToTextFind {
					e.State.Find("")
				} else {
					e.focus.Focus()
				}
			})
			return
		}
		if e.showJSONPath && e.path.index != nil && e.version == e.Buffer.Version() {
			e.path.locate(e.Cursor())
			e.renderBreadcrumb(c)
		}
		// 本帧仍构建原编辑器，让已打开的普通查找栏在切换前关闭。
		source()
	})
	return pane
}

func (e *FormatEditor) renderBreadcrumb(c *ui.Context) {
	t := c.Theme()
	path := e.path
	revealCurrent := e.breadcrumbPath != path.expression
	e.breadcrumbPath = path.expression
	ui.ScrollHorizontal(c.Key("json-path")).Absolute().Right(t.Space(4)).Bottom(t.Space(4)).ZIndex(1).
		MaxWidthPercent(80).AlignItems(ui.Center).Gap(t.Space(.25)).Padding(t.Space(.5), t.Space(1)).
		Background(t.Surface).Border(1, t.Border).Radius(t.Radius).Clip().
		Role(ui.RoleNavigation).Label("JSONPath").Children(func() {
		end := 0
		for i, segment := range path.segments {
			if i > 0 {
				ui.Text(c, "›").Shrink(0).SingleLine().TextColor(t.TextMuted).Role(ui.RoleNone).PassThrough()
			}
			end += len(segment)
			expression := path.expression[:end]
			label := strings.TrimPrefix(segment, ".")
			crumb := ui.Button(c.Key(i), "").Shrink(0).MaxWidth(t.Space(36)).
				Border(0, ui.Transparent).Padding(t.Space(.5), t.Space(1.25)).Radius(max(0, t.Radius-2)).
				Cursor(ui.CursorPointer).KeepFocus().Label(label).Tooltip(expression)
			crumb.Children(func() {
				ui.Text(c, label).MinWidth(0).SingleLine().TruncateMiddle().
					Font("monospace").FontSize(t.Rem(.8125))
			})
			if i == len(path.segments)-1 {
				crumb.Current(ui.CurrentLocation)
				if revealCurrent {
					crumb.ScrollIntoView()
				}
			}
			if crumb.Clicked() {
				e.filter.Start(expression)
				c.Invalidate()
			}
		}
	})
}
