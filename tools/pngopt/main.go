// pngopt 无损压缩内嵌进程序的 PNG 图标：按最高压缩级别重新编码像素数据，保留影响显示的色彩辅助块
// （cHRM、gAMA、sRGB、iCCP、bKGD），去掉不影响显示的元数据（tEXt、zTXt、iTXt、tIME、eXIf 等）。
// 重新编码后逐像素与原图比对，一致且更小时才写回，否则保持原文件不变。
//
// 用法：go run ./tools/pngopt <文件>...（web/scripts/gen-icons.mjs 生成图标后会自动调用）
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"os"
)

// pngMagic 为 PNG 文件头
var pngMagic = []byte("\x89PNG\r\n\x1a\n")

// keepChunks 为重新编码后需要保留的辅助块：它们会改变图像的显示效果
var keepChunks = map[string]bool{"cHRM": true, "gAMA": true, "sRGB": true, "iCCP": true, "bKGD": true}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: go run ./tools/pngopt <文件>...")
		os.Exit(2)
	}
	failed := false
	for _, p := range os.Args[1:] {
		before, after, err := optimizeFile(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", p, err)
			failed = true
			continue
		}
		fmt.Printf("%s: %d -> %d 字节\n", p, before, after)
	}
	if failed {
		os.Exit(1)
	}
}

// optimizeFile 压缩一个文件，返回压缩前后的大小；没有变小时不写回，前后大小相同。
func optimizeFile(path string) (int, int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, err
	}
	out, err := optimize(raw)
	if err != nil {
		return len(raw), len(raw), err
	}
	if len(out) >= len(raw) {
		return len(raw), len(raw), nil
	}
	st, err := os.Stat(path)
	if err != nil {
		return len(raw), len(raw), err
	}
	if err := os.WriteFile(path, out, st.Mode().Perm()); err != nil {
		return len(raw), len(raw), err
	}
	return len(raw), len(out), nil
}

// optimize 返回无损重新编码后的 PNG；像素与原图不一致时返回错误。
func optimize(raw []byte) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	kept, err := ancillary(raw)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, src); err != nil {
		return nil, err
	}
	out, err := insertChunks(buf.Bytes(), kept)
	if err != nil {
		return nil, err
	}
	dst, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		return nil, err
	}
	if !samePixels(src, dst) {
		return nil, errors.New("重新编码后像素不一致")
	}
	return out, nil
}

// ancillary 按原顺序取出需要保留的辅助块（含长度与校验，原样拷贝）。
func ancillary(raw []byte) ([][]byte, error) {
	if !bytes.HasPrefix(raw, pngMagic) {
		return nil, errors.New("不是 PNG 文件")
	}
	var out [][]byte
	for i := len(pngMagic); i < len(raw); {
		if i+12 > len(raw) {
			return nil, errors.New("PNG 数据块不完整")
		}
		n := int(binary.BigEndian.Uint32(raw[i:]))
		end := i + 12 + n
		if n < 0 || end > len(raw) {
			return nil, errors.New("PNG 数据块长度无效")
		}
		if keepChunks[string(raw[i+4:i+8])] {
			out = append(out, raw[i:end])
		}
		i = end
	}
	return out, nil
}

// insertChunks 把辅助块插到 IHDR 之后（规范要求这些块位于 IDAT 之前）。
func insertChunks(encoded []byte, chunks [][]byte) ([]byte, error) {
	if len(chunks) == 0 {
		return encoded, nil
	}
	// Go 的编码器总是先写 IHDR：文件头 8 字节 + IHDR 块 25 字节
	ihdrEnd := len(pngMagic) + 12 + 13
	if len(encoded) < ihdrEnd || string(encoded[len(pngMagic)+4:len(pngMagic)+8]) != "IHDR" {
		return nil, errors.New("编码结果缺少 IHDR")
	}
	var out bytes.Buffer
	out.Write(encoded[:ihdrEnd])
	for _, c := range chunks {
		// 原样拷贝前再校验一次 CRC，避免把损坏的块带进新文件
		n := len(c) - 12
		if binary.BigEndian.Uint32(c[8+n:]) != crc32.ChecksumIEEE(c[4:8+n]) {
			return nil, fmt.Errorf("辅助块 %s 校验失败", c[4:8])
		}
		out.Write(c)
	}
	out.Write(encoded[ihdrEnd:])
	return out.Bytes(), nil
}

// samePixels 逐像素比较两幅图。都是 8 位非预乘 RGBA 时直接比较原始字节（全透明像素的颜色值也要一致），
// 其余类型按 16 位非预乘 RGBA 比较。
func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	r := a.Bounds()
	na, okA := a.(*image.NRGBA)
	nb, okB := b.(*image.NRGBA)
	if okA && okB {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			ra := na.Pix[na.PixOffset(r.Min.X, y) : na.PixOffset(r.Max.X-1, y)+4]
			rb := nb.Pix[nb.PixOffset(r.Min.X, y) : nb.PixOffset(r.Max.X-1, y)+4]
			if !bytes.Equal(ra, rb) {
				return false
			}
		}
		return true
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			ca := color.NRGBA64Model.Convert(a.At(x, y))
			cb := color.NRGBA64Model.Convert(b.At(x, y))
			if ca != cb {
				return false
			}
		}
	}
	return true
}
