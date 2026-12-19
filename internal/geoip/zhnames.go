package geoip

import (
	"bufio"
	_ "embed"
	"strings"
	"sync"
)

// zhNamesData 是中文名称对照表，格式见文件开头的说明。放在数据文件里，避免中文字面量被当作待翻译文案提取。
//
//go:embed zhnames.txt
var zhNamesData string

// zhSuffixes 是完整名称查不到时依次尝试去掉的后缀（比较前已转小写）。
var zhSuffixes = []string{" city", " shi", " district", " qu", " county", " xian", " town", " zhen", " sheng"}

var zhNames = sync.OnceValue(func() map[string]string {
	m := make(map[string]string, 1024)
	sc := bufio.NewScanner(strings.NewReader(zhNamesData))
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		en, zh, ok := strings.Cut(line, "\t")
		if !ok || zh == "" {
			continue
		}
		qual, name, ok := strings.Cut(en, "|")
		if !ok {
			qual, name = "", en
		}
		m[zhKey(qual, name)] = zh
	}
	return m
})

// zhNorm 统一英文名的写法：去掉括号部分（DB-IP 常写成「Chengdu (Wuhou Qu)」）、统一撇号、转小写。
func zhNorm(s string) string {
	if i := strings.IndexByte(s, '('); i >= 0 {
		s = s[:i]
	}
	s = strings.ReplaceAll(s, "’", "'")
	return strings.ToLower(strings.TrimSpace(s))
}

func zhKey(qual, name string) string {
	if qual == "" {
		return zhNorm(name)
	}
	return zhNorm(qual) + "|" + zhNorm(name)
}

// zhName 返回英文地名对应的中文名，依次按省份（region 的英文名）、国家代码、不限定查找；
// 完整名称都查不到时去掉常见后缀再查一次，仍查不到时改查括号里的上级地名。没有收录时返回空串。
func zhName(name, region, country string) string {
	if name == "" {
		return ""
	}
	m := zhNames()
	try := func(n string) string {
		for _, q := range []string{region, country} {
			if q == "" {
				continue
			}
			if v := m[zhNorm(q)+"|"+n]; v != "" {
				return v
			}
		}
		return m[n]
	}
	if v := zhLookup(zhNorm(name), try); v != "" {
		return v
	}
	// 街道、乡镇等查不到时，用括号里的上级区县名（「Chaowai (Chaoyang Qu)」显示为朝阳）
	if i := strings.IndexByte(name, '('); i >= 0 {
		if inner, _, ok := strings.Cut(name[i+1:], ")"); ok {
			return zhLookup(zhNorm(inner), try)
		}
	}
	return ""
}

// zhLookup 先按完整名称查，查不到时去掉常见后缀再查。
func zhLookup(n string, try func(string) string) string {
	if n == "" {
		return ""
	}
	if v := try(n); v != "" {
		return v
	}
	for _, suf := range zhSuffixes {
		if s, ok := strings.CutSuffix(n, suf); ok && s != "" {
			if v := try(s); v != "" {
				return v
			}
		}
	}
	return ""
}

// zhCountries 是对照表适用的国家与地区。其他国家不查表，避免「Central」「Islands」等通用英文名被误译。
var zhCountries = map[string]bool{"CN": true, "HK": true, "MO": true, "TW": true}

// pickZh 按简体中文取名称：库里有 zh-CN 时直接用；没有时（限中国大陆与港澳台）按对照表把英文名换成中文，
// 对照表也没有时保留英文名。
func (n names) pickZh(region, country string) string {
	if v := n["zh-CN"]; v != "" {
		return v
	}
	if zhCountries[country] {
		if v := zhName(n["en"], region, country); v != "" {
			return v
		}
	}
	return n.pick("zh-CN")
}
