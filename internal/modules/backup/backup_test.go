package backup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/backup"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/mailer"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/modules/storage"
	"github.com/wangwanjie/gately/internal/servername"
)

// fakeStorage 把写入保存在内存里。
type fakeStorage struct {
	files   map[string][]byte
	putErr  error
	removed []string
}

func (f *fakeStorage) MountList() []storage.MountInfo { return nil }
func (f *fakeStorage) PutFile(mount, dir, name string, data []byte, mode os.FileMode) error {
	if f.putErr != nil {
		return f.putErr
	}
	f.files[dir+"/"+name] = data
	return nil
}
func (f *fakeStorage) ListNames(mount, dir string) ([]string, error) {
	var out []string
	for k := range f.files {
		if strings.HasPrefix(k, dir+"/") {
			out = append(out, strings.TrimPrefix(k, dir+"/"))
		}
	}
	return out, nil
}
func (f *fakeStorage) RemoveFile(mount, p string) error {
	f.removed = append(f.removed, p)
	delete(f.files, p)
	return nil
}

func newModule(t *testing.T, st Storage) (*Module, string) {
	t.Helper()
	// 固定全局服务器名称，避免测试结果随运行机器的主机名变化
	servername.Set("test-host")
	t.Cleanup(func() { servername.Set("") })
	dir := t.TempDir()
	s, err := config.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "account.json"), []byte(`{"user":"a"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m := New(st)
	if err := m.Init(module.Env{Store: s, Logs: logbuf.New(100, nil)}); err != nil {
		t.Fatal(err)
	}
	return m, dir
}

func TestRunLocalPrunesOldBackups(t *testing.T) {
	m, dir := newModule(t, nil)
	m.cfg.Settings.Keep = 2
	base := time.Date(2026, 1, 1, 3, 0, 0, 0, time.Local)
	for i := 0; i < 4; i++ {
		at := base.Add(time.Duration(i) * 24 * time.Hour)
		m.now = func() time.Time { return at }
		st := m.Run(false)
		if len(st.Results) != 1 || !st.Results[0].OK {
			t.Fatalf("第 %d 次备份失败: %+v", i, st.Results)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(dir, localDirName))
	if len(entries) != 2 {
		t.Fatalf("应只保留 2 份，实际 %d", len(entries))
	}
	// 保留的应是最新的两份
	if entries[0].Name() != backup.Name("test-host", base.Add(48*time.Hour), false) {
		t.Fatalf("保留了错误的文件: %s", entries[0].Name())
	}
}

func TestRunEncryptedAndRemoteTarget(t *testing.T) {
	fs := &fakeStorage{files: map[string][]byte{}}
	m, dir := newModule(t, fs)
	m.cfg.Settings.Password = "pw"
	m.cfg.Targets = []Target{{Key: "t", Name: "NAS", Enable: true, Mount: "m", Dir: "bk"}}
	st := m.Run(true)
	if len(st.Results) != 2 || !st.Results[0].OK || !st.Results[1].OK {
		t.Fatalf("结果不符: %+v", st.Results)
	}
	if len(fs.files) != 1 {
		t.Fatalf("远程应写入一份: %v", fs.files)
	}
	for k, data := range fs.files {
		if !strings.HasSuffix(k, backup.ExtEncrypted) || !backup.IsEncrypted(data) {
			t.Fatalf("远程备份未加密: %s", k)
		}
		files, err := backup.Parse(data, "pw")
		if err != nil || string(files["account.json"]) != `{"user":"a"}` {
			t.Fatalf("解密后内容不符: %v %v", files, err)
		}
	}
	// 本地备份目录不应被打进备份
	if _, err := os.Stat(filepath.Join(dir, localDirName)); err != nil {
		t.Fatal(err)
	}
}

func TestRunReportsFailurePerTarget(t *testing.T) {
	fs := &fakeStorage{files: map[string][]byte{}, putErr: errors.New("磁盘已满")}
	m, _ := newModule(t, fs)
	m.cfg.Targets = []Target{{Key: "t", Name: "NAS", Enable: true, Mount: "m"}}
	st := m.Run(false)
	if !st.Results[0].OK || st.Results[1].OK || !strings.Contains(st.Results[1].Error, "磁盘已满") {
		t.Fatalf("本地应成功、远程应失败: %+v", st.Results)
	}
}

func TestRunWithoutDestination(t *testing.T) {
	m, _ := newModule(t, nil)
	m.cfg.Settings.LocalEnable = false
	st := m.Run(false)
	if len(st.Results) != 1 || st.Results[0].OK {
		t.Fatalf("没有目的地应报告失败: %+v", st.Results)
	}
}

func TestSettingsValidate(t *testing.T) {
	s := Settings{Schedule: "not cron"}
	if s.Validate() == nil {
		t.Fatal("非法表达式应被拒绝")
	}
	s = Settings{}
	if err := s.Validate(); err != nil || s.Schedule != defaultSchedule || s.Keep != defaultKeep {
		t.Fatalf("默认值不符: %+v %v", s, err)
	}
	s = Settings{Keep: 1000}
	if s.Validate() == nil {
		t.Fatal("过大的保留数量应被拒绝")
	}
}

type secretsRouter struct{ mux *http.ServeMux }

func (r secretsRouter) HandleFunc(pattern string, h http.HandlerFunc) { r.mux.HandleFunc(pattern, h) }

// TestSecrets 验证查看备份口令明文接口返回真实口令。
func TestSecrets(t *testing.T) {
	m, _ := newModule(t, nil)
	m.cfg.Settings.Password = "pw"
	mux := http.NewServeMux()
	m.Routes(secretsRouter{mux})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/secrets", nil))
	var got map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if rec.Code != 200 || got["password"] != "pw" {
		t.Fatalf("应返回口令明文: %d %s", rec.Code, rec.Body.String())
	}
}

// fakeMailer 记录发出的邮件。
type fakeMailer struct {
	sent []mailer.Attachment
	subj []string
	keys []string
	err  error
}

func (f *fakeMailer) MailChannels() []mailer.Channel {
	return []mailer.Channel{{Key: "m1", Name: "邮箱", To: "a@example.com"}}
}
func (f *fakeMailer) SendMail(_ context.Context, key, subject, _ string, att *mailer.Attachment) error {
	if f.err != nil {
		return f.err
	}
	f.keys = append(f.keys, key)
	f.subj = append(f.subj, subject)
	f.sent = append(f.sent, *att)
	return nil
}

func TestMailTargetValidate(t *testing.T) {
	ok := Target{Name: "邮件", Kind: KindMail, Channel: " m1 ", Mount: "x", Dir: "y"}
	if err := ok.Validate(); err != nil || ok.Channel != "m1" || ok.Mount != "" || ok.Dir != "" {
		t.Fatalf("邮件目的地规范化: %+v %v", ok, err)
	}
	if err := (&Target{Name: "邮件", Kind: KindMail}).Validate(); err == nil {
		t.Fatal("邮件目的地必须选择渠道")
	}
	if err := (&Target{Name: "x", Kind: "ftp"}).Validate(); err == nil {
		t.Fatal("未知类型应被拒绝")
	}
	old := Target{Name: "旧", Mount: "m", Dir: "/d/"}
	if err := old.Validate(); err != nil || old.Kind != KindMount || old.Dir != "d" {
		t.Fatalf("旧配置（无 kind）应按挂载点处理: %+v %v", old, err)
	}
}

// TestMailTargetRequiresPassword：未设置口令时绝不发出明文备份；设置口令后发送加密附件。
func TestMailTargetRequiresPassword(t *testing.T) {
	m, _ := newModule(t, nil)
	fm := &fakeMailer{}
	m.SetMailer(fm)
	m.cfg.Settings.LocalEnable = false
	m.cfg.Targets = []Target{{Key: "t1", Name: "邮件", Enable: true, Kind: KindMail, Channel: "m1"}}

	st := m.Run(true)
	if len(st.Results) != 1 || st.Results[0].OK || !strings.Contains(st.Results[0].Error, "口令") {
		t.Fatalf("无口令应失败并提示口令: %+v", st.Results)
	}
	if len(fm.sent) != 0 {
		t.Fatal("未加密备份不应发出")
	}

	m.cfg.Settings.Password = "pw-12345678"
	st = m.Run(true)
	if len(st.Results) != 1 || !st.Results[0].OK {
		t.Fatalf("设置口令后应成功: %+v", st.Results)
	}
	if len(fm.sent) != 1 || !strings.HasSuffix(fm.sent[0].Name, backup.ExtEncrypted) || fm.keys[0] != "m1" {
		t.Fatalf("附件应为加密备份: %+v %v", fm.sent, fm.keys)
	}
	if _, err := backup.Parse(fm.sent[0].Data, "pw-12345678"); err != nil {
		t.Fatalf("附件应能用口令解开: %v", err)
	}
	if _, err := backup.Parse(fm.sent[0].Data, ""); err == nil {
		t.Fatal("附件不应能无口令解开")
	}

	// 有服务器标识时，附件名与主题都带上它，收件人能区分来源
	servername.Set("hk-main")
	t.Cleanup(func() { servername.Set("") })
	m.Run(true)
	if len(fm.sent) != 2 || !strings.Contains(fm.sent[1].Name, "-hk-main-") || !strings.Contains(fm.subj[1], "[hk-main]") {
		t.Fatalf("附件名和主题应带服务器标识: %v %v", fm.sent[1].Name, fm.subj)
	}
}

func TestMailTargetFailures(t *testing.T) {
	m, _ := newModule(t, nil)
	m.cfg.Settings.LocalEnable = false
	m.cfg.Settings.Password = "pw-12345678"
	m.cfg.Targets = []Target{{Key: "t1", Name: "邮件", Enable: true, Kind: KindMail, Channel: "m1"}}
	// 通知中心未编译
	if st := m.Run(false); st.Results[0].OK || !strings.Contains(st.Results[0].Error, "通知中心") {
		t.Fatalf("无邮件能力应失败: %+v", st.Results)
	}
	// 发送失败原样返回
	m.SetMailer(&fakeMailer{err: errors.New("535 auth failed")})
	if st := m.Run(false); st.Results[0].OK || !strings.Contains(st.Results[0].Error, "535") {
		t.Fatalf("发送失败应记录: %+v", st.Results)
	}
	// 超过附件上限
	if r := m.writeMail(m.cfg.Targets[0], "", "n.zip.enc", make([]byte, maxMailBytes+1), true); r.OK || !strings.Contains(r.Error, "上限") {
		t.Fatalf("超限应拒绝: %+v", r)
	}
}

func TestMailChannelsEndpoint(t *testing.T) {
	m, _ := newModule(t, nil)
	w := httptest.NewRecorder()
	m.handleMailChannels(w, httptest.NewRequest("GET", "/mail-channels", nil))
	if !strings.Contains(w.Body.String(), "[]") {
		t.Fatalf("无邮件能力应返回空列表: %s", w.Body.String())
	}
	m.SetMailer(&fakeMailer{})
	w = httptest.NewRecorder()
	m.handleMailChannels(w, httptest.NewRequest("GET", "/mail-channels", nil))
	if !strings.Contains(w.Body.String(), "m1") {
		t.Fatalf("应列出渠道: %s", w.Body.String())
	}
}

func TestRunNamesFilesWithServerLabel(t *testing.T) {
	fs := &fakeStorage{files: map[string][]byte{}}
	m, dir := newModule(t, fs)
	m.cfg.Settings.Keep = 1
	m.cfg.Targets = []Target{{Key: "t", Name: "NAS", Enable: true, Mount: "m", Dir: "bk"}}
	// 另一台服务器已在同一目录留有备份，本机清理不得删除
	other := backup.Name("other.example.com", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), false)
	fs.files["bk/"+other] = []byte("x")
	servername.Set("NAS.example.com")
	t.Cleanup(func() { servername.Set("") })
	base := time.Date(2026, 1, 1, 3, 0, 0, 0, time.Local)
	for i := 0; i < 2; i++ {
		at := base.Add(time.Duration(i) * 24 * time.Hour)
		m.now = func() time.Time { return at }
		if st := m.Run(false); !st.Results[0].OK {
			t.Fatalf("备份失败: %+v", st.Results)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(dir, localDirName))
	if len(entries) != 1 || !strings.Contains(entries[0].Name(), "-nas.example.com-") {
		t.Fatalf("本地文件名应带服务器标识: %v", entries)
	}
	if _, ok := fs.files["bk/"+other]; !ok {
		t.Fatalf("不应清理其他服务器的备份: %v", fs.files)
	}
	if len(fs.files) != 2 {
		t.Fatalf("远程应剩本机 1 份加其他服务器 1 份: %v", fs.files)
	}
}
