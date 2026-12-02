package editor

import mygoeditor "github.com/egoist/mygo/ui/editor"

// SnapshotBytes collects the editor's normalized text without joining a string first.
func SnapshotBytes(snapshot mygoeditor.Snapshot) []byte {
	data := make([]byte, 0, snapshot.Len())
	snapshot.Chunks(0, snapshot.Len(), func(text string) bool {
		data = append(data, text...)
		return true
	})
	return data
}
