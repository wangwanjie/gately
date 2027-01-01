package explain

import (
	"strings"
	"testing"
)

func TestPathKey(t *testing.T) {
	cases := map[string]string{
		"":                 "",
		"   ":              "",
		"data/share":       "",
		"./x":              "",
		"*":                "",
		"/mnt/a/":          "/mnt/a",
		"/mnt//a/./b/../c": "/mnt/a/c",
		"/":                "/",
		" /mnt/a ":         "/mnt/a",
		`D:\Data\Share\`:   "d:/data/share",
		"X:":               "x:/",
		"c:/Users/A":       "c:/users/a",
		`\\NAS\Share\x`:    "unc:/nas/share/x",
		`a\b`:              "",
	}
	for in, want := range cases {
		if got := pathKey(in); got != want {
			t.Errorf("pathKey(%q) = %q，期望 %q", in, got, want)
		}
	}
}

func TestOverlapsBoundary(t *testing.T) {
	yes := [][2]string{
		{"/mnt/a", "/mnt/a"},
		{"/mnt/a/b", "/mnt/a"},
		{"/mnt", "/mnt/a"},
		{"/mnt/a", "/"},
		{"d:/data/x", "d:/data"},
		{"x:/foo", "x:/"},
	}
	no := [][2]string{
		{"/mnt/ab", "/mnt/a"},
		{"/mnt/a", "/mnt/ab"},
		{"/mnt/a", ""},
		{"", "/mnt/a"},
		{"/mnt/a", "/srv"},
		{"d:/data", "/data"},
		{"d:/data2", "d:/data"},
	}
	for _, c := range yes {
		if !overlaps(c[0], c[1]) {
			t.Errorf("overlaps(%q, %q) 应为 true", c[0], c[1])
		}
	}
	for _, c := range no {
		if overlaps(c[0], c[1]) {
			t.Errorf("overlaps(%q, %q) 应为 false", c[0], c[1])
		}
	}
}

func pathFixture() map[string][]byte {
	return map[string][]byte{
		"storage": []byte(`{"mounts":[
			{"key":"s1","name":"数据盘","enable":true,"type":"local","path":"/mnt/data/"},
			{"key":"s2","name":"网盘","enable":true,"type":"webdav","url":"https://dav.example.com","password":"secret-pw"},
			{"key":"s3","name":"云盘目录","enable":false,"type":"local","path":"/mnt/cloud/docs"},
			{"key":"s4","name":"空闲","enable":true,"type":"local","path":"/srv/empty"}]}`),
		"backup": []byte(`{"settings":{},"targets":[
			{"key":"b1","name":"旧目标","enable":true,"mount":"s1"},
			{"key":"b2","name":"网盘备份","enable":false,"kind":"mount","mount":"s2"},
			{"key":"b3","name":"邮件","enable":true,"kind":"mail","mount":"s2"}]}`),
		"ssl": []byte(`{"certs":[
			{"key":"c1","remark":"主证书","enable":true,"deploys":[{"enable":true,"type":"storage","connection":"s2","dir":"certs"},{"enable":true,"type":"local","dir":"/mnt/data/certs"}]},
			{"key":"c2","remark":"其他","enable":true,"deploys":[{"enable":true,"type":"local","dir":"/etc/nginx/ssl"}]}]}`),
		"webdav": []byte(`{"enable":true,"users":[
			{"name":"alice","password":"pw-alice","root":"/mnt/data/alice"},
			{"name":"bob","password":"pw-bob","root":"/mnt/database"},
			{"name":"carol","password":"pw-carol","disabled":true,"mounts":[{"name":"x","path":"/srv/x"},{"name":"云","path":"/mnt/cloud/"}]}]}`),
		"ftp":       []byte(`{"enable":false,"users":[{"name":"ftp1","password":"p","root":"/mnt"}]}`),
		"smb":       []byte(`{"enable":true,"users":[{"name":"rel","password":"p","root":"mnt/data"},{"name":"empty","password":"p","root":""}]}`),
		"fileusers": []byte(`{"users":[{"name":"shared","password":"p","root":"/mnt/data/shared"}]}`),
		"filebrowser": []byte(`{"instances":[
			{"key":"f1","name":"文件站","enable":true,"sources":[{"path":"/home"},{"path":"/mnt/data/media"}]},
			{"key":"f2","name":"无关","enable":true,"sources":[{"path":"/opt"}]}]}`),
		"webservice": []byte(`{"listeners":[{"key":"l1","name":"HTTPS","enable":true,"sites":[
			{"key":"st","name":"静态","enable":true,"type":"static","root":"/mnt/data/www"},
			{"key":"px","name":"代理","enable":true,"type":"proxy","root":"/mnt/data/ignored"},
			{"key":"lc","name":"分路径","enable":true,"type":"panel","locations":[{"prefix":"/a","deny":"404","root":"/mnt/data/x"},{"prefix":"/files","action":"static","root":"/mnt/data/files"}]}]}]}`),
		"rclone": []byte(`{"mounts":[
			{"key":"r1","name":"网盘挂载","enable":true,"mountPoint":"/mnt/cloud","password":"rc-secret"},
			{"key":"r2","name":"Windows","enable":true,"mountPoint":"X:"},
			{"key":"r3","name":"自动盘符","enable":true,"mountPoint":"*"}]}`),
	}
}

func refIDs(im Impact) []string {
	var out []string
	for _, r := range im.Refs {
		out = append(out, r.Module+":"+r.Type+":"+r.Key+":"+r.Effect)
	}
	return out
}

func TestAnalyzeStorageLocal(t *testing.T) {
	im := Analyze(pathFixture(), KindStorage, "s1", nil)
	if !im.Found || im.Name != "数据盘" || !im.Enabled {
		t.Fatalf("目标信息不对：%+v", im)
	}
	want := []string{
		"backup:backupTarget:b1:backupTargetLost",
		"webdav:user:alice:dirShared",
		"ftp:user:ftp1:dirShared",
		"fileusers:sharedUser:shared:dirShared",
		"filebrowser:instance:f1:dirShared",
		"webservice:site:st:dirShared",
		"webservice:site:lc:dirShared",
		"ssl:certDeploy:c1:dirShared",
	}
	got := refIDs(im)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("引用不对：\n得到 %v\n期望 %v", got, want)
	}
	// /mnt/database 不在 /mnt/data 之下；相对路径与空路径不推断；停用的 FTP 服务标为未启用
	for _, r := range im.Refs {
		if r.Key == "bob" || r.Key == "rel" || r.Key == "empty" {
			t.Errorf("不应推断 %s", r.Key)
		}
		if r.Key == "ftp1" && r.Enabled {
			t.Error("FTP 服务未启用，引用应标为未启用")
		}
		if r.Effect == EffectDirShared && (!r.Inferred || r.Detail == "") {
			t.Errorf("按目录推断的引用应带依据：%+v", r)
		}
	}
}

func TestAnalyzeStorageRemoteKeyRefsOnly(t *testing.T) {
	im := Analyze(pathFixture(), KindStorage, "s2", nil)
	want := []string{"backup:backupTarget:b2:backupTargetLost", "ssl:certDeploy:c1:deployLost"}
	if got := refIDs(im); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("远端挂载只按 key 引用：得到 %v", got)
	}
	// 证书有显示名称时优先显示，没有时用文件名
	if (sslCert{Name: "家里", Remark: "nas"}).label() != "家里" || (sslCert{Remark: "nas"}).label() != "nas" {
		t.Fatal("证书引用应优先使用显示名称")
	}
}

func TestAnalyzeStorageNoRefsAndMissing(t *testing.T) {
	im := Analyze(pathFixture(), KindStorage, "s4", nil)
	if !im.Found || len(im.Refs) != 0 {
		t.Fatalf("无引用：%+v", im)
	}
	im = Analyze(pathFixture(), KindStorage, "nope", nil)
	if im.Found || len(im.Refs) != 0 {
		t.Fatalf("不存在的挂载：%+v", im)
	}
	im = Analyze(map[string][]byte{}, KindStorage, "s1", nil)
	if im.Found || im.Refs == nil {
		t.Fatalf("没有配置时应为未找到且引用为空列表：%+v", im)
	}
}

func TestAnalyzeRclone(t *testing.T) {
	im := Analyze(pathFixture(), KindRclone, "r1", nil)
	// carol 停用（多目录之一在挂载点下）、FTP 的 /mnt 包含挂载点、本地存储挂载在挂载点之下
	want := []string{
		"webdav:user:carol:mountGone",
		"ftp:user:ftp1:mountGone",
		"storage:mount:s3:mountGone",
	}
	if got := refIDs(im); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("引用不对：得到 %v，期望 %v", got, want)
	}
	for _, r := range im.Refs {
		if r.Key == "carol" && (r.Enabled || r.Field != "mounts" || r.Detail != "/mnt/cloud/") {
			t.Errorf("多目录用户的引用不对：%+v", r)
		}
	}
	// 自动盘符无法确定位置；盘符挂载点与 Unix 路径不会误配
	if im := Analyze(pathFixture(), KindRclone, "r3", nil); !im.Found || len(im.Refs) != 0 {
		t.Fatalf("自动盘符：%+v", im)
	}
	if im := Analyze(pathFixture(), KindRclone, "r2", nil); len(im.Refs) != 0 {
		t.Fatalf("Windows 盘符：%+v", im)
	}
}

func TestAnalyzePathsNoSecrets(t *testing.T) {
	for _, k := range []string{KindStorage + ":s1", KindStorage + ":s2", KindRclone + ":r1"} {
		kind, key, _ := strings.Cut(k, ":")
		im := Analyze(pathFixture(), kind, key, nil)
		for _, r := range im.Refs {
			joined := r.Name + r.Key + r.Detail + r.ParentName
			for _, secret := range []string{"pw-", "secret", "rc-secret"} {
				if strings.Contains(joined, secret) {
					t.Errorf("结果中不应出现密钥：%+v", r)
				}
			}
		}
	}
}

func TestModulesPaths(t *testing.T) {
	if m := Modules(KindStorage); len(m) == 0 || m[0] != "storage" {
		t.Fatalf("storage 模块列表：%v", m)
	}
	if m := Modules(KindRclone); len(m) == 0 || m[0] != "rclone" {
		t.Fatalf("rclone 模块列表：%v", m)
	}
	if !SharedConfig("fileusers") || SharedConfig("webdav") {
		t.Fatal("SharedConfig 判断不对")
	}
}
