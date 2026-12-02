package editor

import (
	"github.com/egoist/mygo/ui"
	mygoeditor "github.com/egoist/mygo/ui/editor"

	"myjson/internal/locales"
)

// RenderFindBar 调整原生查找栏布局，输入和操作仍由查找栏处理。
func RenderFindBar(c *ui.Context, bar ui.Element, f *mygoeditor.FindBar) {
	renderFindBar(c, bar, f, false, nil)
}

func renderFindBar(c *ui.Context, bar ui.Element, f *mygoeditor.FindBar, focus bool, start func()) {
	t := c.Theme()
	tx := locales.In(c.Locale())
	styleFindBar(c, bar)
	bar.Children(func() {
		ui.Row(c.Key("query")).FillWidth().Children(func() {
			in := f.QueryInput(findField(c, f.Query(), tx.FindQuery()).Grow(1))
			if focus {
				in.Focus()
			}
		})
		if f.Replacing() {
			ui.Row(c.Key("replacement")).FillWidth().Gap(t.Space(1)).AlignItems(ui.Center).Children(func() {
				f.ReplacementInput(findField(c, f.Replacement(), tx.FindReplace()).Grow(1))
				if ui.Button(c, tx.FindReplace()).Shrink(0).Padding(t.Space(0.5), t.Space(2)).FontSize(t.FontSize - 1).Clicked() {
					f.Replace()
				}
				if ui.Button(c, tx.FindReplaceAll()).Shrink(0).Padding(t.Space(0.5), t.Space(2)).FontSize(t.FontSize - 1).Clicked() {
					f.ReplaceAll()
				}
			})
		}
		ui.Row(c.Key("options")).FillWidth().Gap(t.Space(0.5)).AlignItems(ui.Center).Children(func() {
			findToggle(c, f.CaseSensitive(), "Aa", tx.FindMatchCase())
			findToggle(c, f.WholeWord(), "ab", tx.FindWholeWord())
			findToggle(c, f.Regexp(), ".*", tx.FindRegexp())
			findToggle(c, f.InSelection(), "[ ]", tx.FindInSelection())
			if start != nil {
				enabled := false
				if findToggle(c, &enabled, "$", tx.FindJSONPath()).Changed() {
					start()
				}
			}
			findStatus(c, f.Status())
			if findButton(c, "↑", tx.FindPrevious()).Clicked() {
				f.Previous()
			}
			if findButton(c, "↓", tx.FindNext()).Clicked() {
				f.Next()
			}
			if f.CanReplace() && findButton(c, "⇄", tx.FindReplace()).Clicked() {
				f.SetReplacing(!f.Replacing())
				c.Invalidate()
			}
			if findButton(c, "✕", tx.FindClose()).Clicked() {
				f.Close()
			}
		})
	})
}

func styleFindBar(c *ui.Context, bar ui.Element) {
	t := c.Theme()
	bar.Left(t.Space(1)).Right(t.Space(4)).MaxWidth(t.Space(90)).Margin(0, 0, 0, ui.Auto).
		Gap(t.Space(1)).Padding(t.Space(1.5)).Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
}

func findField(c *ui.Context, value *string, placeholder string) ui.Element {
	t := c.Theme()
	return ui.TextInputBase(c, value).MinWidth(0).Placeholder(placeholder).Padding(t.Space(1), t.Space(2)).
		Background(t.Background).Border(1, t.Border).Radius(t.Radius - 2).FontSize(t.FontSize - 1).Label(placeholder)
}

func findButton(c *ui.Context, label, tip string) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(label)).Shrink(0).Padding(t.Space(0.5)).Radius(t.Radius - 2).Label(tip).Tooltip(tip).KeepFocus()
	b.Children(func() { ui.Text(c, label).FontSize(t.FontSize - 1) })
	return b
}

func findToggle(c *ui.Context, on *bool, label, tip string) ui.Element {
	t := c.Theme()
	b := ui.ToggleBase(c.Key(label), on).Shrink(0).Padding(t.Space(0.5)).Radius(t.Radius - 2).Label(tip).Tooltip(tip).KeepFocus()
	if *on {
		b.Background(t.Accent.Alpha(0.2)).TextColor(t.Accent)
	}
	b.Children(func() { ui.Text(c, label).FontSize(t.FontSize - 1) })
	return b
}

func findStatus(c *ui.Context, text string) ui.Element {
	t := c.Theme()
	return ui.Text(c, text).Grow(1).MinWidth(0).SingleLine().FontSize(t.FontSize - 2).
		TextColor(t.TextMuted).FontFeatures("tnum").Role(ui.RoleStatus)
}
