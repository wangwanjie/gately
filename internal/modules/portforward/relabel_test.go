package portforward

import (
	"io"
	"log"
	"testing"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 规则改名热更新时沿用同一个日志写入器：旧配置上已建立的连接（含两次更新之前的）也使用新名称。
func TestUpdateRelabelsExistingConnections(t *testing.T) {
	buf := logbuf.New(100, log.New(io.Discard, "", 0))
	rule := Rule{Key: "r", Name: "A", Enable: true, Protocols: []string{"tcp"}, ListenPorts: "1", TargetAddresses: []string{"127.0.0.1"}}
	s := defaultSettings()
	r := newRunner(rule, s, buf.Logger("A"))
	first := r.current()
	rule.Name = "B"
	r.update(rule, s, buf.Logger("B"))
	rule.Name = "C"
	r.update(rule, s, buf.Logger("C"))
	if got := first.log.Source(); got != "C" {
		t.Fatalf("最初配置上的连接日志来源 = %q", got)
	}
	if got := r.current().log.Source(); got != "C" {
		t.Fatalf("当前配置日志来源 = %q", got)
	}
	es := buf.Since(0)
	if last := es[len(es)-1]; last.Source != "C" {
		t.Fatalf("热更新日志来源 = %q", last.Source)
	}
}
