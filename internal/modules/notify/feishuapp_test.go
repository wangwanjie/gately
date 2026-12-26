package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
)

// feishuCall 是假飞书服务收到的一次发消息请求。
type feishuCall struct {
	idType, auth string
	body         map[string]string
}

// fakeFeishu 模拟飞书开放平台：App Secret 为 good 时签发令牌，发给 ou_bad 的消息按机器人不可用返回 HTTP 400。
func fakeFeishu(t *testing.T) (*httptest.Server, *[]feishuCall) {
	t.Helper()
	calls := &[]feishuCall{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /open-apis/auth/v3/tenant_access_token/internal", func(w http.ResponseWriter, r *http.Request) {
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		if b["app_id"] != "cli_a" || b["app_secret"] != "good" {
			_, _ = w.Write([]byte(`{"code":10014,"msg":"app secret invalid"}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","tenant_access_token":"t-123","expire":7200}`))
	})
	mux.HandleFunc("POST /open-apis/im/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		c := feishuCall{idType: r.URL.Query().Get("receive_id_type"), auth: r.Header.Get("Authorization")}
		_ = json.NewDecoder(r.Body).Decode(&c.body)
		*calls = append(*calls, c)
		if c.body["receive_id"] == "ou_bad" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":230013,"msg":"Bot has NO availability to this user."}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"success","data":{}}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, calls
}

// 自建应用：先换令牌，再按接收者格式选择 ID 类型逐个发送；访客文本按原文放进 text 标签。
func TestFeishuAppSend(t *testing.T) {
	srv, calls := fakeFeishu(t)
	msg := NewMessage(events.Event{Type: events.WAFBlocked, Title: "WAF 拦截了请求", Level: events.LevelWarn, Time: time.Now(),
		Message: `GET /<at user_id="all">x</at>`}, "")
	ch := Channel{Kind: KindFeishuApp, URL: srv.URL + "/", User: "cli_a", Secret: "good", Target: "oc_1,ou_1,on_1,a@example.com,7be5"}
	if err := send(context.Background(), ch, msg); err != nil {
		t.Fatal(err)
	}
	want := []string{"chat_id", "open_id", "union_id", "email", "user_id"}
	if len(*calls) != len(want) {
		t.Fatalf("应发送 %d 次，实际 %d", len(want), len(*calls))
	}
	uuids := map[string]bool{}
	for i, c := range *calls {
		if c.idType != want[i] || c.auth != "Bearer t-123" || c.body["msg_type"] != "post" {
			t.Fatalf("第 %d 次请求不对: %+v", i, c)
		}
		if n := len(c.body["uuid"]); n == 0 || n > 50 {
			t.Fatalf("uuid 长度应为 1~50: %q", c.body["uuid"])
		}
		uuids[c.body["uuid"]] = true
	}
	if len(uuids) != len(want) {
		t.Fatal("不同接收者的 uuid 应不同")
	}
	var content struct {
		ZhCN struct {
			Title   string                `json:"title"`
			Content [][]map[string]string `json:"content"`
		} `json:"zh_cn"`
	}
	if err := json.Unmarshal([]byte((*calls)[0].body["content"]), &content); err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, p := range content.ZhCN.Content {
		if len(p) != 1 || p[0]["tag"] != "text" {
			t.Fatalf("每段应只有一个 text 标签: %+v", p)
		}
		lines = append(lines, p[0]["text"])
	}
	if content.ZhCN.Title != msg.Title || strings.Join(lines, "\n") != msg.Text {
		t.Fatalf("标题或正文不对: %+v", content)
	}
}

// 部分接收者失败：其余照常发送、错误指明接收者；重试沿用同一 uuid，由飞书去重；另一条事件使用新的 uuid。
func TestFeishuAppPartialFailure(t *testing.T) {
	srv, calls := fakeFeishu(t)
	ch := Channel{Key: "k", Kind: KindFeishuApp, URL: srv.URL, User: "cli_a", Secret: "good", Target: "ou_bad,oc_1"}
	msg := testMsg()
	for range 2 {
		err := send(context.Background(), ch, msg)
		if err == nil || !strings.Contains(err.Error(), "ou_bad: ") || !strings.Contains(err.Error(), "230013") || strings.Contains(err.Error(), "oc_1") {
			t.Fatalf("错误应只指明失败的接收者与原因: %v", err)
		}
	}
	if len(*calls) != 4 || (*calls)[1].body["receive_id"] != "oc_1" {
		t.Fatalf("一个接收者失败不应影响其余接收者: %+v", *calls)
	}
	if (*calls)[1].body["uuid"] != (*calls)[3].body["uuid"] {
		t.Fatal("同一事件重试应沿用相同 uuid")
	}
	msg.Event.Time = msg.Event.Time.Add(time.Second)
	_ = send(context.Background(), ch, msg)
	if (*calls)[5].body["uuid"] == (*calls)[1].body["uuid"] {
		t.Fatal("不同事件应使用不同 uuid")
	}
}

// 应用凭证错误、地址不是飞书接口时失败，且不会继续发消息。
func TestFeishuAppAuthFailure(t *testing.T) {
	srv, calls := fakeFeishu(t)
	ch := Channel{Kind: KindFeishuApp, URL: srv.URL, User: "cli_a", Secret: "wrong", Target: "oc_1"}
	if err := send(context.Background(), ch, testMsg()); err == nil || !strings.Contains(err.Error(), "app secret invalid") {
		t.Fatalf("应带上飞书返回的原因: %v", err)
	}
	for _, body := range []string{"<html>hello</html>", `{"code":0,"msg":"ok"}`} {
		page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))
		ch.URL = page.URL
		if err := send(context.Background(), ch, testMsg()); err == nil {
			t.Fatalf("响应 %q 没有令牌，应失败", body)
		}
		page.Close()
	}
	if len(*calls) != 0 {
		t.Fatal("没有拿到令牌时不应发消息")
	}
}

// 换令牌与发消息两次请求都经渠道的代理。
func TestFeishuAppUsesProxy(t *testing.T) {
	srv, _ := fakeFeishu(t)
	var hits atomic.Int32
	ch := Channel{Kind: KindFeishuApp, URL: srv.URL, User: "cli_a", Secret: "good", Target: "oc_1", Proxy: recordingProxy(t, &hits)}
	if err := send(context.Background(), ch, testMsg()); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 {
		t.Fatalf("两次请求都应经代理，实际 %d", hits.Load())
	}
}

// 超长且需要大量转义的正文截断后，请求体不超过飞书富文本 30 KB 的上限。
func TestFeishuAppContentLimit(t *testing.T) {
	for _, unit := range []string{"测", "<"} {
		s, err := feishuContent(Message{Title: "t", Text: strings.Repeat(unit, 100000)})
		if err != nil {
			t.Fatal(err)
		}
		if len(s) > 28<<10 {
			t.Fatalf("%q 的内容过长: %d 字节", unit, len(s))
		}
	}
}

func TestFeishuAppValidate(t *testing.T) {
	many := strings.Repeat("oc_x,", maxFeishuReceivers) + "oc_y"
	for i, c := range []Channel{
		{Secret: "s", Target: "oc_1"},
		{User: "cli_a", Target: "oc_1"},
		{User: "cli_a", Secret: "s", Target: " ， "},
		{User: "cli_a", Secret: "s", Target: "oc_1", URL: "open.larksuite.com"},
	} {
		c.Name, c.Kind = "a", KindFeishuApp
		if c.Validate() == nil {
			t.Errorf("第 %d 项应校验失败", i)
		}
	}
	c := Channel{Name: "a", Kind: KindFeishuApp, User: " cli_a ", Secret: " s ", Target: " oc_A， ou_b;\noc_A ,, a@example.com "}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.User != "cli_a" || c.Secret != "s" || c.Target != "oc_A,ou_b,a@example.com" {
		t.Fatalf("应去掉空白、空项与重复项: %+v", c)
	}
	// 重复项不计入数量，超过上限的不同接收者被拒绝
	c.Target = many
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i := range maxFeishuReceivers + 1 {
		ids = append(ids, "oc_"+string(rune('a'+i)))
	}
	c.Target = strings.Join(ids, ",")
	if c.Validate() == nil {
		t.Fatal("接收者超过上限应校验失败")
	}
}

// 一个接收者一直失败时，其余接收者对每个事件只收到一次；它也不挡住渠道中后面积压的消息。
func TestFeishuAppBackfillOnlyFailedReceivers(t *testing.T) {
	srv, calls := fakeFeishu(t)
	m, _ := newRetryModule(t, Settings{}, &flakySender{})
	m.sender = send
	now := time.Now()
	m.now = func() time.Time { return now }
	// 密钥出现在接收者的错误信息里时会替换为 ***，此时仍要保留失败名单
	ch := Channel{Key: "a", Name: "A", Enable: true, Kind: KindFeishuApp, URL: srv.URL, User: "cli_a", Secret: "good", CipherKey: "ou_bad", Target: "ou_bad,oc_1"}
	m.cfg.Channels = []Channel{ch}
	msg := testMsg()
	if err := m.deliver("r", ch, msg); err == nil {
		t.Fatal("有接收者失败时应返回错误")
	}
	// 渠道中断期间积压、还没有任何接收者收到的消息，排在后面
	later := msg
	later.Title = "later"
	m.enqueue("r", ch, later)
	for range 3 {
		now = now.Add(time.Hour)
		m.runBackfill(context.Background())
	}
	got := map[string]int{}
	for _, c := range *calls {
		if c.body["receive_id"] == "oc_1" {
			got[c.body["content"]]++
		}
	}
	if len(got) != 2 {
		t.Fatalf("oc_1 应收到两条不同的消息: %v", got)
	}
	for content, n := range got {
		if n != 1 {
			t.Fatalf("oc_1 重复收到 %d 次: %s", n, content)
		}
	}
	if len(m.pend.items) != 2 || len(m.pend.items[1].Receivers) != 1 || m.pend.items[1].Receivers[0] != "ou_bad" {
		t.Fatalf("应只剩失败的接收者待补推: %+v", m.pend.items)
	}
	// 从渠道中删掉失效的接收者后，积压的消息随之结束
	m.cfg.Channels[0].Target = "oc_1"
	n := len(*calls)
	now = now.Add(time.Hour)
	m.runBackfill(context.Background())
	if len(m.pend.items) != 0 || len(*calls) != n {
		t.Fatalf("删除接收者后不应再发送: %+v", m.pend.items)
	}
}
