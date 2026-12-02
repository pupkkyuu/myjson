package json

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"slices"
	"sort"
	"strconv"
)

// PathIndex locates JSONPath segments by byte offset in one valid JSON document.
// The index is immutable after construction.
type PathIndex struct {
	nodes []pathNode
}

type pathNode struct {
	start, end int
	parent     int
	key        string
	arrayIndex int // -1 for an object member
}

// IndexPaths validates the document and indexes each value in source order.
// Blank documents have neither an index nor a diagnostic.
func IndexPaths(source []byte) (*PathIndex, []Diagnostic) {
	return indexPaths(nil, source)
}

// IndexPathsContext stops indexing obsolete documents. Cancellation produces
// neither an index nor a diagnostic.
func IndexPathsContext(ctx context.Context, source []byte) (*PathIndex, []Diagnostic) {
	return indexPaths(ctx, source)
}

func indexPaths(ctx context.Context, source []byte) (*PathIndex, []Diagnostic) {
	if len(bytes.Trim(source, jsonWhitespace)) == 0 {
		return nil, nil
	}
	decoder := jsontext.NewDecoder(bytes.NewBuffer(source))
	nodes := []pathNode{{}} // root
	parent := 0
	for tokens := 0; ; tokens++ {
		if ctx != nil && tokens%1024 == 0 && ctx.Err() != nil {
			return nil, nil
		}
		previousEnd := int(decoder.InputOffset())
		container, count := decoder.StackIndex(decoder.StackDepth())
		token, err := decoder.ReadToken()
		if err != nil {
			return nil, diagnosticsForError(source, err)
		}
		end := int(decoder.InputOffset())
		kind := token.Kind()
		switch kind {
		case jsontext.KindEndObject, jsontext.KindEndArray:
			nodes[parent].end = end
			parent = nodes[parent].parent
		default:
			node := 0
			switch container {
			case jsontext.KindBeginObject:
				if count%2 == 0 {
					start := tokenStart(source, previousEnd, end)
					nodes = append(nodes, pathNode{start: start, parent: parent, key: token.String(), arrayIndex: -1})
					continue // the next token starts this member's value
				}
				node = len(nodes) - 1
			case jsontext.KindBeginArray:
				start := tokenStart(source, previousEnd, end)
				node = len(nodes)
				nodes = append(nodes, pathNode{start: start, parent: parent, arrayIndex: int(count)})
			}
			if kind == jsontext.KindBeginObject || kind == jsontext.KindBeginArray {
				parent = node
			} else {
				nodes[node].end = end
			}
		}
		if decoder.StackDepth() == 0 {
			if diagnostics := diagnosticsAfterValue(source, end); len(diagnostics) != 0 {
				return nil, diagnostics
			}
			return &PathIndex{nodes: nodes}, nil
		}
	}
}

func tokenStart(source []byte, previousEnd, end int) int {
	return end - len(bytes.TrimLeft(source[previousEnd:end], jsonWhitespace+",:"))
}

// SegmentsAt returns the path from $ to the innermost member or array value.
// A caret immediately after a value still belongs to that value.
func (p *PathIndex) SegmentsAt(offset int) []string {
	return p.Segments(p.NodeAt(offset))
}

// NodeAt identifies the innermost value at offset within this index.
func (p *PathIndex) NodeAt(offset int) int {
	node := sort.Search(len(p.nodes), func(i int) bool { return p.nodes[i].start > offset }) - 1
	for node > 0 && offset > p.nodes[node].end {
		node = p.nodes[node].parent
	}
	return max(0, node)
}

// Segments returns the path to a node identified by NodeAt.
func (p *PathIndex) Segments(node int) []string {
	segments := make([]string, 0, 4)
	for node > 0 {
		n := p.nodes[node]
		segments = append(segments, n.segment())
		node = n.parent
	}
	segments = append(segments, "$")
	slices.Reverse(segments)
	return segments
}

func (n pathNode) segment() string {
	if n.arrayIndex >= 0 {
		return "[" + strconv.Itoa(n.arrayIndex) + "]"
	}
	if isPathIdentifier(n.key) {
		return "." + n.key
	}
	quoted, _ := jsontext.AppendQuote([]byte{'['}, n.key) // the decoder already validated the key
	return string(append(quoted, ']'))
}

func isPathIdentifier(key string) bool {
	for i, r := range key {
		if r != '_' && !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') &&
			!(i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return key != ""
}
