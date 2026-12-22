package logbuf

import (
	"io"
	"log"
	"testing"
)

// 改名后 With 派生的写入器也使用新标签，已写入的日志保持原标签。
func TestLoggerSetSource(t *testing.T) {
	b := New(10, log.New(io.Discard, "", 0))
	lg := b.Logger("old")
	derived := lg.With(Fields{"k": "v"})
	lg.Infof("one")
	lg.SetSource("new")
	lg.Infof("two")
	derived.Warnf("three")
	derived.ServerErrorLogHook(nil, nil).Print("http: four")
	es := b.Since(0)
	if len(es) != 4 {
		t.Fatalf("entries = %d", len(es))
	}
	want := []string{"old", "new", "new", "new"}
	for i, e := range es {
		if e.Source != want[i] {
			t.Fatalf("entry %d (%s) source = %q, want %q", i, e.Message, e.Source, want[i])
		}
	}
	if derived.Source() != "new" || derived.Field("k") != "v" {
		t.Fatalf("derived = %q %q", derived.Source(), derived.Field("k"))
	}
}
