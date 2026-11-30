package notify

import (
	"context"
	"encoding/base64"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/mailer"
)

// TestSendMailAttachment：经假 SMTP 服务发送带附件的邮件，解析后附件内容、文件名、正文、收件人都正确，
// 含点号开头的行（SMTP 透明性）也原样保留。
func TestSendMailAttachment(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := serveFakeSMTP(ln)
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	p, _ := strconv.Atoi(port)
	m := New()
	m.cfg.Channels = []Channel{
		{Key: "m1", Name: "邮箱", Enable: true, Kind: KindSMTP, Host: host, Port: p, Security: SecurityNone, From: "from@example.com", Target: "a@example.com, b@example.com"},
		{Key: "off", Enable: false, Kind: KindSMTP, Host: host, Port: p},
		{Key: "tg", Enable: true, Kind: KindTelegram},
	}
	chs := m.MailChannels()
	if len(chs) != 1 || chs[0].Key != "m1" || chs[0].To != "a@example.com, b@example.com" {
		t.Fatalf("只应列出已启用的邮件渠道: %+v", chs)
	}
	payload := []byte("\x00\x01binary\r\n.\r\n.dot line\n" + strings.Repeat("x", 5000))
	err = m.SendMail(context.Background(), "m1", "备份 主题", "正文\n第二行", &mailer.Attachment{Name: "gately-backup-20260101-030000.zip.enc", Data: payload})
	if err != nil {
		t.Fatal(err)
	}
	var raw string
	select {
	case raw = <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("SMTP 服务没有收到邮件")
	}
	msg, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if subj, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject")); subj != "备份 主题" {
		t.Fatalf("主题: %q", subj)
	}
	if msg.Header.Get("To") != "a@example.com, b@example.com" {
		t.Fatalf("收件人: %q", msg.Header.Get("To"))
	}
	mt, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/mixed" {
		t.Fatalf("Content-Type: %v %v", mt, err)
	}
	mr := multipart.NewReader(msg.Body, params["boundary"])
	body, err := mr.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	text := readB64(t, body)
	if string(text) != "正文\n第二行" {
		t.Fatalf("正文: %q", text)
	}
	att, err := mr.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	if att.FileName() != "gately-backup-20260101-030000.zip.enc" {
		t.Fatalf("附件名: %q", att.FileName())
	}
	if data := readB64(t, att); string(data) != string(payload) {
		t.Fatalf("附件内容被改动: %d 字节 vs %d", len(data), len(payload))
	}
	if _, err := mr.NextPart(); err == nil {
		t.Fatal("不应有第三段")
	}
}

func readB64(t *testing.T, p *multipart.Part) []byte {
	t.Helper()
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := p.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			break
		}
	}
	out, err := base64.StdEncoding.DecodeString(strings.NewReplacer("\r", "", "\n", "").Replace(sb.String()))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestSendMailRejectsUnavailableChannel：未启用、非邮件类型、不存在的渠道都不能发送。
func TestSendMailRejectsUnavailableChannel(t *testing.T) {
	m := New()
	m.cfg.Channels = []Channel{{Key: "off", Kind: KindSMTP}, {Key: "tg", Enable: true, Kind: KindTelegram}}
	for _, k := range []string{"off", "tg", "none"} {
		if err := m.SendMail(context.Background(), k, "s", "t", nil); err == nil {
			t.Fatalf("渠道 %s 不应可发送", k)
		}
	}
}

// TestSendMailRedactsPassword：发送失败的错误信息不含渠道密码。
func TestSendMailRedactsPassword(t *testing.T) {
	old := smtpDeliverFn
	defer func() { smtpDeliverFn = old }()
	smtpDeliverFn = func(context.Context, Channel, string, string, *mailer.Attachment) error {
		return context.DeadlineExceeded
	}
	m := New()
	m.cfg.Channels = []Channel{{Key: "m", Enable: true, Kind: KindSMTP, Secret: "pw123456"}}
	smtpDeliverFn = func(context.Context, Channel, string, string, *mailer.Attachment) error {
		return &net.OpError{Op: "auth pw123456", Err: context.DeadlineExceeded}
	}
	err := m.SendMail(context.Background(), "m", "s", "t", nil)
	if err == nil || strings.Contains(err.Error(), "pw123456") {
		t.Fatalf("错误应已脱敏: %v", err)
	}
}
