package i18n

import (
	"maps"
	"strings"
	"sync"
	"testing"
)

// 编码后再解码得到原来的非空译文；各语言缺少的键、空译文与空键都被略去。
func TestPackLocalesRoundTrip(t *testing.T) {
	in := map[string]map[string]string{
		"en": {"保存失败: %v": "Save failed: %v", "多行\n文案": "multi\nline", "只有英语": "English only", "空译文": "", "": "empty key"},
		"ja": {"保存失败: %v": "保存に失敗しました: %v", "多行\n文案": "複数\n行"},
	}
	p, err := PackLocales(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Values) != 2 {
		t.Fatalf("应输出两种语言，实际 %d", len(p.Values))
	}
	for lang, src := range in {
		got, err := UnpackLocale(p.Keys, p.Values[lang])
		if err != nil {
			t.Fatalf("%s 解码失败: %v", lang, err)
		}
		want := map[string]string{}
		for k, v := range src {
			if k != "" && v != "" {
				want[k] = v
			}
		}
		if !maps.Equal(got, want) {
			t.Fatalf("%s 解码结果 %v，期望 %v", lang, got, want)
		}
	}
	// 输出只取决于输入：重复编码字节一致，提交的文件不会无故变化
	p2, err := PackLocales(in)
	if err != nil {
		t.Fatal(err)
	}
	if string(p2.Keys) != string(p.Keys) || string(p2.Values["en"]) != string(p.Values["en"]) {
		t.Fatal("相同输入的编码结果应一致")
	}
}

// 没有任何键时也能正常编码解码。
func TestPackLocalesEmpty(t *testing.T) {
	p, err := PackLocales(map[string]map[string]string{"en": {}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := UnpackLocale(p.Keys, p.Values["en"])
	if err != nil || len(got) != 0 {
		t.Fatalf("空译文表解码应为空: %v %v", got, err)
	}
}

// 键或译文含 NUL 会破坏分隔，编码时拒绝。
func TestPackLocalesRejectsNUL(t *testing.T) {
	for _, m := range []map[string]string{{"a\x00b": "x"}, {"键": "x\x00y"}} {
		if _, err := PackLocales(map[string]map[string]string{"en": m}); err == nil {
			t.Fatalf("含 NUL 的译文应被拒绝: %q", m)
		}
	}
}

// 损坏的数据、截断的数据、与键表不匹配的译文都返回错误。
func TestUnpackLocaleErrors(t *testing.T) {
	a, err := PackLocales(map[string]map[string]string{"en": {"甲": "A", "乙": "B"}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := PackLocales(map[string]map[string]string{"en": {"甲": "A", "乙": "B", "丙": "C"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := UnpackLocale([]byte("not zstd"), a.Values["en"]); err == nil {
		t.Fatal("键表损坏应返回错误")
	}
	if _, err := UnpackLocale(a.Keys, []byte("not zstd")); err == nil {
		t.Fatal("译文损坏应返回错误")
	}
	if _, err := UnpackLocale(a.Keys, a.Values["en"][:len(a.Values["en"])/2]); err == nil {
		t.Fatal("截断的译文应返回错误")
	}
	// b 的译文按 b 的键表（三条）编码：用 a 的键表解码时要么字典不符，要么条数不一致，都不能返回错位的结果
	if m, err := UnpackLocale(a.Keys, b.Values["en"]); err == nil {
		t.Fatalf("译文与键表不匹配时应返回错误，得到 %v", m)
	}
}

// 解码结果复用解压缓冲区的子串，多个协程同时解码互不影响（配合 -race）。
func TestUnpackLocaleConcurrent(t *testing.T) {
	src := map[string]string{}
	for i := range 200 {
		src["文案"+strings.Repeat("长", i)] = "text" + strings.Repeat("x", i)
	}
	p, err := PackLocales(map[string]map[string]string{"en": src})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	bad := make(chan struct{}, 16)
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := UnpackLocale(p.Keys, p.Values["en"])
			if err != nil || !maps.Equal(got, src) {
				bad <- struct{}{}
			}
		}()
	}
	wg.Wait()
	close(bad)
	if len(bad) > 0 {
		t.Fatalf("%d 个协程的解码结果不一致", len(bad))
	}
}

// 内嵌的全部语言都能解码且译文条数正常；没有编译进来的语言返回错误。
func TestEmbeddedLocalesDecode(t *testing.T) {
	for _, lang := range Langs {
		if lang == SourceLang {
			continue
		}
		m, err := readLocale(lang)
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if len(m) < 1000 {
			t.Fatalf("%s 的译文条数异常: %d", lang, len(m))
		}
	}
	if _, err := readLocale("xx"); err == nil {
		t.Fatal("没有编译进来的语言应返回错误")
	}
}
