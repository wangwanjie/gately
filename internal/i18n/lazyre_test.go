package i18n

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

// compiledCount 返回译文表里已编译正则的模板数。
func compiledCount(c *catalog) int {
	n := 0
	for _, t := range c.tmpls {
		if t.re != nil {
			n++
		}
	}
	return n
}

// 建表时不编译任何模板正则，翻译一句话只编译固定片段出现在句中的少数模板。
func TestTemplateRegexpCompiledLazily(t *testing.T) {
	if !slices.Contains(Langs, "en") {
		t.Skip("本次编译不含英语译文")
	}
	m, err := readLocale("en")
	if err != nil {
		t.Fatal(err)
	}
	c := buildCatalog(m)
	if len(c.tmpls) < 100 {
		t.Fatalf("英语模板数量异常: %d", len(c.tmpls))
	}
	if n := compiledCount(c); n != 0 {
		t.Fatalf("建表后不应编译正则，已编译 %d 个", n)
	}
	got := c.translate("en", "保存失败: 磁盘已满", 0)
	if got == "保存失败: 磁盘已满" {
		t.Fatalf("应翻译带参数的模板，得到 %q", got)
	}
	if n := compiledCount(c); n == 0 || n > len(c.tmpls)/10 {
		t.Fatalf("翻译一句话应只编译少量模板，实际 %d / %d", n, len(c.tmpls))
	}
}

// pattern 与原先建表时直接拼接的正则一致：%d 只匹配整数、末尾动词取到句末、其余非贪婪，固定片段按字面匹配。
func TestTemplatePattern(t *testing.T) {
	c := buildCatalog(map[string]string{
		"共 %d 条（%s）":    "Total %d (%s)",
		"加载 %s 失败: %v":  "Failed to load %s: %v",
		"%s.*[x] %s 结束": "%s done %s",
		"进度 100%% %s":   "Progress 100%% %s",
	})
	want := map[string]string{
		"共 %d 条（%s）":    `(?s)共 (-?\d+) 条（(.+?)）`,
		"加载 %s 失败: %v":  `(?s)加载 (.+?) 失败: (.+)`,
		"%s.*[x] %s 结束": `(?s)(.+?)\.\*\[x\] (.+?) 结束`,
		"进度 100%% %s":   `(?s)进度 100% (.+)`,
	}
	for k, p := range want {
		tp := c.byKey[k]
		if tp == nil {
			t.Fatalf("缺少模板 %q", k)
		}
		if got := tp.pattern(); got != p {
			t.Errorf("%q 的正则为 %q，期望 %q", k, got, p)
		}
		if _, err := regexp.Compile(tp.pattern()); err != nil {
			t.Errorf("%q 的正则无法编译: %v", k, err)
		}
	}
	cases := map[string]string{
		"共 12 条（已启用）":        "Total 12 (已启用)",
		"共 x 条（已启用）":         "共 x 条（已启用）",
		"加载 a.json 失败: 权限不足": "Failed to load a.json: 权限不足",
		"甲.*[x] 乙 结束":        "甲 done 乙",
		"甲ab[x] 乙 结束":        "甲ab[x] 乙 结束",
		"进度 100% 完成了":        "Progress 100% 完成了",
	}
	for in, out := range cases {
		if got := c.translate("en", in, 0); got != out {
			t.Errorf("翻译 %q 得到 %q，期望 %q", in, got, out)
		}
	}
}

// 正则不可用（编译失败）时按不匹配处理：整句、句中替换与更长模板检查都不 panic，原文保持不变。
func TestTemplateRegexpUnavailable(t *testing.T) {
	c := buildCatalog(map[string]string{"加载 %s 失败": "Failed to load %s"})
	tp := c.byKey["加载 %s 失败"]
	tp.reOnce.Do(func() {})
	if tp.regexp() != nil {
		t.Fatal("正则应不可用")
	}
	in := "前缀 加载 a 失败 后缀"
	if got := c.translateSlow("en", in, 0); got != in {
		t.Fatalf("正则不可用时应原样返回，得到 %q", got)
	}
	if got := replaceAllIndex(tp, in, func([]int) string { return "x" }); got != in {
		t.Fatalf("replaceAllIndex 应原样返回，得到 %q", got)
	}
	if c.longerInside(in, []int32{0}, 0) {
		t.Fatal("正则不可用时不应判定为包含更长模板")
	}
	// 格式串精确匹配不依赖正则，仍然可用
	if got := c.translate("en", "加载 %s 失败", 0); got != "Failed to load %s" {
		t.Fatalf("格式串本身应精确匹配，得到 %q", got)
	}
}

// 多个协程同时首次用到同一模板时只编译一次，结果一致（配合 -race 检查数据竞争）。
func TestTemplateRegexpConcurrent(t *testing.T) {
	c := buildCatalog(map[string]string{"连接 %s 超时（%d 秒）": "Connection to %s timed out (%d s)"})
	tp := c.byKey["连接 %s 超时（%d 秒）"]
	var wg sync.WaitGroup
	res := make([]*regexp.Regexp, 32)
	outs := make([]string, 32)
	for i := range res {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res[i] = tp.regexp()
			outs[i] = c.translateSlow("en", "连接 host-"+strings.Repeat("a", i)+" 超时（5 秒）", 0)
		}(i)
	}
	wg.Wait()
	for i := range res {
		if res[i] == nil || res[i] != res[0] {
			t.Fatalf("第 %d 个协程拿到的正则不同", i)
		}
		want := "Connection to host-" + strings.Repeat("a", i) + " timed out (5 s)"
		if outs[i] != want {
			t.Fatalf("第 %d 个协程翻译为 %q，期望 %q", i, outs[i], want)
		}
	}
}
