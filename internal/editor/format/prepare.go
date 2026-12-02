package format

import (
	"strings"

	mygoeditor "github.com/egoist/mygo/ui/editor"

	"myjson/pkg/json"
)

// OutputPolicy 指定成功输出是否需要再次校验 JSON。
type OutputPolicy uint8

const (
	ValidateOutput OutputPolicy = iota
	// ValidJSONOutput 仅用于成功输出必然是合法 JSON 或空白文档的变换。
	ValidJSONOutput
)

var bufferLineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// SkipBlank 让结构化 JSON 操作保留空白文档；转义类操作不使用此策略。
func SkipBlank(transform func(string) (string, error)) func(string) (string, error) {
	return func(source string) (string, error) {
		if json.IsBlank(source) {
			return source, nil
		}
		return transform(source)
	}
}

// PrepareTransform 在后台准备结果；失败诊断对应原文，成功诊断对应规范化后的输出。
// 调用方须检查错误及快照版本后再提交。
func PrepareTransform(snapshot mygoeditor.Snapshot, transform func(string) (string, error), policy OutputPolicy) (PreparedTransform, error) {
	return prepareTransform(snapshot, transform, policy, false, false)
}

func prepareTransform(snapshot mygoeditor.Snapshot, transform func(string) (string, error), policy OutputPolicy, indexPaths, reusePath bool) (PreparedTransform, error) {
	source := snapshot.String()
	result := PreparedTransform{Version: snapshot.Version(), Text: source}
	text, err := transform(source)
	if err != nil {
		result.Diagnostics = json.DiagnosticsForError(source, err)
		return result, err
	}
	// Buffer.Set 保留行尾信息，但编辑器和诊断使用 LF 文本。
	result.Text = text
	normalized := text
	if strings.ContainsRune(text, '\r') {
		normalized = bufferLineBreaks.Replace(text)
	}
	result.Changed = normalized != source
	if indexPaths && (result.Changed || !reusePath) {
		index, diagnostics := json.IndexPaths([]byte(normalized))
		result.path = documentPath{index: index, checked: true}
		result.Diagnostics = diagnostics
	} else if policy != ValidJSONOutput {
		result.Diagnostics = json.Validate(normalized)
	}
	return result, nil
}
