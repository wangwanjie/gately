package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// sizeStep 是体积取整的粒度（KB）：链接器按页对齐，小于 64 KB 的差异只是噪声。
const sizeStep = 64

// roundKB 把 KB 数四舍五入到 sizeStep 的整数倍。
func roundKB(kb int64) int {
	return int((kb + sizeStep/2) / sizeStep * sizeStep)
}

// measureParallel 为测量各模块体积时同时编译的数量。
const measureParallel = 4

// measured 是实测结果，单位 KB，已按 sizeStep 取整。
type measured struct {
	Base    int
	Modules map[string]int
	Langs   map[string]int
}

// binarySize 用给定标签编译 ./cmd/gately 到临时文件并返回体积（KB，未取整）。
func binarySize(goos, goarch, tags string) (int64, error) {
	tmp, err := os.MkdirTemp("", "custombuild-measure-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "gately")
	env := []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"}
	if err := run(".", env, "go", "build", "-trimpath", "-tags", goTags(tags), "-ldflags", "-s -w", "-o", bin, "./cmd/gately"); err != nil {
		return 0, err
	}
	st, err := os.Stat(bin)
	if err != nil {
		return 0, err
	}
	return st.Size() / 1024, nil
}

// dependents 返回依赖 id 的全部可选模块（含多级依赖），不含 id 自己。
func dependents(m manifest, id string) []string {
	var out []string
	for changed := true; changed; {
		changed = false
		for _, e := range m.Modules {
			if e.ID == id || slices.Contains(out, e.ID) {
				continue
			}
			for _, dep := range e.Requires {
				if dep == id || slices.Contains(out, dep) {
					out = append(out, e.ID)
					changed = true
					break
				}
			}
		}
	}
	return out
}

// measure 按 modules.json 实测 goos/goarch 下的体积：
//   - Base：全部模块、全部语言
//   - 每个可选模块：全量体积减去「去掉该模块及依赖它的模块」的体积，再扣掉依赖者自己的份额，得到该模块独占的体积
//   - 每个语言档位：全量体积减去该档位（Go 标签与前端语言包一起裁剪）的体积
//
// 前端按语言档位重新构建，结束时恢复为全部语言的构建结果。
func measure(m manifest, goos, goarch string) (measured, error) {
	res := measured{Modules: map[string]int{}, Langs: map[string]int{}}
	fullLocales := ""
	for _, l := range m.Languages {
		if len(l.Tags) == 0 {
			fullLocales = strings.Join(l.Locales, ",")
		}
	}
	buildWeb := func(locales string) error {
		return run("web", []string{"GATELY_LOCALES=" + locales}, "pnpm", "build")
	}
	if err := buildWeb(fullLocales); err != nil {
		return res, err
	}
	base, err := binarySize(goos, goarch, "")
	if err != nil {
		return res, err
	}
	res.Base = roundKB(base)
	fmt.Printf("完整版 %d KB\n", base)

	// raw 记录「去掉该模块及依赖它的模块」后的减少量，用于扣除依赖者份额。
	// 各次编译互不依赖，并行执行；同时编译的数量有上限，避免链接占满内存
	raw := map[string]int64{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var errs []error
	sem := make(chan struct{}, measureParallel)
	for _, e := range m.Modules {
		if e.Core {
			continue
		}
		tags := []string{e.Tag}
		for _, d := range dependents(m, e.ID) {
			for _, o := range m.Modules {
				if o.ID == d {
					tags = append(tags, o.Tag)
				}
			}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			size, err := binarySize(goos, goarch, strings.Join(tags, ","))
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("测量去掉 %s 后的体积失败: %w", e.ID, err))
				return
			}
			raw[e.ID] = base - size
			fmt.Printf("去掉 %s（含依赖者 %d 个）减少 %d KB\n", e.ID, len(tags)-1, base-size)
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return res, err
	}
	for _, e := range m.Modules {
		if e.Core {
			continue
		}
		own := raw[e.ID]
		// 直接依赖者的减少量已含其自身的依赖者，只扣直接一层避免重复扣除
		for _, o := range m.Modules {
			if slices.Contains(o.Requires, e.ID) {
				own -= raw[o.ID]
			}
		}
		res.Modules[e.ID] = roundKB(max(own, 0))
	}

	for _, l := range m.Languages {
		if len(l.Tags) == 0 {
			res.Langs[l.ID] = 0
			continue
		}
		if err := buildWeb(strings.Join(l.Locales, ",")); err != nil {
			return res, err
		}
		size, err := binarySize(goos, goarch, strings.Join(l.Tags, ","))
		if err != nil {
			return res, err
		}
		res.Langs[l.ID] = roundKB(max(base-size, 0))
		fmt.Printf("语言档位 %s 减少 %d KB\n", l.ID, base-size)
	}
	// 恢复全部语言的前端，避免留下被裁剪的 web/dist
	if err := buildWeb(fullLocales); err != nil {
		return res, err
	}
	return res, nil
}

var (
	idLine   = regexp.MustCompile(`^\s*"id":\s*"([^"]+)"`)
	sizeLine = regexp.MustCompile(`^(\s*"sizeKB":\s*)\d+(,?)\s*$`)
	baseLine = regexp.MustCompile(`^(\s*"baseSizeKB":\s*)\d+(,?)\s*$`)
)

// applySizes 在 modules.json 原文里改写 baseSizeKB 与各模块、语言档位的 sizeKB，其余格式保持不变。
// sizeKB 属于它之前最近出现的 id；没有实测值的 id（核心模块）保持原样。
func applySizes(raw string, res measured) string {
	lines := strings.Split(raw, "\n")
	cur := ""
	for i, line := range lines {
		if mm := idLine.FindStringSubmatch(line); mm != nil {
			cur = mm[1]
			continue
		}
		if mm := baseLine.FindStringSubmatch(line); mm != nil {
			lines[i] = mm[1] + strconv.Itoa(res.Base) + mm[2]
			continue
		}
		if mm := sizeLine.FindStringSubmatch(line); mm != nil {
			if v, ok := res.Modules[cur]; ok {
				lines[i] = mm[1] + strconv.Itoa(v) + mm[2]
			} else if v, ok := res.Langs[cur]; ok {
				lines[i] = mm[1] + strconv.Itoa(v) + mm[2]
			}
		}
	}
	return strings.Join(lines, "\n")
}
