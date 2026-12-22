package i18n

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/klauspost/compress/zstd"
)

// 内嵌译文的存储格式：各语言的键（源码中文）完全相同，逐个语言整表压缩会把同一份键重复存 9 遍，约占压缩后体积的四成。
// 因此键只存一份 locales/keys.zst（全部语言键的并集，排序后以 NUL 分隔），每种语言的 locales/<语言>.zst
// 只存与键表逐条对应的译文（同样以 NUL 分隔，空串表示该语言没有这条译文）。
// 两者都用 zstd 压缩，译文以键表为原始字典：译文里常夹带原文片段（专有名词、格式动词、路径）。
// 程序已为导入 Lucky 配置链接了 zstd 解码器，这里不增加代码体积；编码只在 i18nsync 中使用，不会链接进程序。
const (
	keysFile = "locales/keys.zst"
	// packDictID 是译文帧引用的字典编号，编码与解码必须一致
	packDictID = 1
	// packMaxSize 限制单个解压结果的大小，防止损坏的数据占用过多内存
	packMaxSize = 64 << 20
)

// localeFile 返回语言译文在内嵌文件系统中的路径。
func localeFile(lang string) string {
	return "locales/" + lang + ".zst"
}

// PackedLocales 是编码后的内嵌译文：Keys 为键表，Values 按语言存放译文表。
type PackedLocales struct {
	Keys   []byte
	Values map[string][]byte
}

// PackLocales 把各语言的译文（键为源码中文）编码为内嵌格式。键或译文含 NUL 时返回错误；空键没有意义（Tr 不翻译空串），直接忽略。
// 输出只取决于输入，便于提交与校验。
func PackLocales(langs map[string]map[string]string) (*PackedLocales, error) {
	set := map[string]struct{}{}
	for lang, m := range langs {
		for k, v := range m {
			if strings.IndexByte(k, 0) >= 0 || strings.IndexByte(v, 0) >= 0 {
				return nil, fmt.Errorf("%s 的译文含有 NUL 字符: %q", lang, k)
			}
			if k != "" {
				set[k] = struct{}{}
			}
		}
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	rawKeys := []byte(strings.Join(keys, "\x00"))
	out := &PackedLocales{Values: map[string][]byte{}}
	var err error
	if out.Keys, err = zstdEncode(rawKeys, nil); err != nil {
		return nil, err
	}
	vals := make([]string, len(keys))
	for lang, m := range langs {
		for i, k := range keys {
			vals[i] = m[k]
		}
		if out.Values[lang], err = zstdEncode([]byte(strings.Join(vals, "\x00")), rawKeys); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// zstdEncode 以最高压缩率编码，dict 非空时作为原始字典。
func zstdEncode(src, dict []byte) ([]byte, error) {
	opts := []zstd.EOption{zstd.WithEncoderLevel(zstd.SpeedBestCompression), zstd.WithEncoderConcurrency(1)}
	if dict != nil {
		opts = append(opts, zstd.WithEncoderDictRaw(packDictID, dict))
	}
	enc, err := zstd.NewWriter(nil, opts...)
	if err != nil {
		return nil, err
	}
	defer enc.Close()
	return enc.EncodeAll(src, nil), nil
}

// zstdDecode 解码一个 zstd 数据块，dict 非空时作为原始字典。
func zstdDecode(src, dict []byte) ([]byte, error) {
	opts := []zstd.DOption{zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true), zstd.WithDecoderMaxMemory(packMaxSize)}
	if dict != nil {
		opts = append(opts, zstd.WithDecoderDictRaw(packDictID, dict))
	}
	dec, err := zstd.NewReader(nil, opts...)
	if err != nil {
		return nil, err
	}
	defer dec.Close()
	return dec.DecodeAll(src, nil)
}

// UnpackLocale 解码一种语言的译文，返回键到非空译文的映射。
// 键与译文都是解压结果的子串，不再逐条分配内存。
func UnpackLocale(keysZst, valuesZst []byte) (map[string]string, error) {
	rawKeys, err := zstdDecode(keysZst, nil)
	if err != nil {
		return nil, fmt.Errorf("键表解压失败: %w", err)
	}
	rawVals, err := zstdDecode(valuesZst, rawKeys)
	if err != nil {
		return nil, fmt.Errorf("译文解压失败: %w", err)
	}
	if len(rawKeys) == 0 {
		return map[string]string{}, nil
	}
	ks, vs := string(rawKeys), string(rawVals)
	n := strings.Count(ks, "\x00") + 1
	if strings.Count(vs, "\x00")+1 != n {
		return nil, errors.New("译文条数与键表不一致")
	}
	m := make(map[string]string, n)
	for range n {
		k, krest, _ := strings.Cut(ks, "\x00")
		v, vrest, _ := strings.Cut(vs, "\x00")
		ks, vs = krest, vrest
		if v != "" {
			m[k] = v
		}
	}
	return m, nil
}
