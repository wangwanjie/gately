package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// chunk 构造一个 PNG 数据块。
func chunk(typ string, data []byte) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, uint32(len(data)))
	b.WriteString(typ)
	b.Write(data)
	_ = binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(append([]byte(typ), data...)))
	return b.Bytes()
}

// samplePNG 生成一张带渐变与半透明像素的图，按最低压缩级别编码并在 IHDR 后插入 extra 数据块。
func samplePNG(t *testing.T, extra ...[]byte) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 64, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			img.SetNRGBA(x, y, color.NRGBA{uint8(x * 4), uint8(y * 5), 128, uint8(255 - x)})
		}
	}
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	ihdrEnd := len(pngMagic) + 25
	var out bytes.Buffer
	out.Write(raw[:ihdrEnd])
	for _, c := range extra {
		out.Write(c)
	}
	out.Write(raw[ihdrEnd:])
	return out.Bytes()
}

// chunkTypes 列出 PNG 中的数据块类型。
func chunkTypes(raw []byte) []string {
	var out []string
	for i := len(pngMagic); i+8 <= len(raw); {
		n := int(binary.BigEndian.Uint32(raw[i:]))
		out = append(out, string(raw[i+4:i+8]))
		i += 12 + n
	}
	return out
}

// 重新编码后体积变小、像素一致，保留色彩辅助块并去掉文本与时间元数据。
func TestOptimizeKeepsColorChunks(t *testing.T) {
	chrm := chunk("cHRM", make([]byte, 32))
	raw := samplePNG(t, chrm, chunk("tEXt", []byte("Comment\x00hello")), chunk("tIME", make([]byte, 7)))
	out, err := optimize(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) >= len(raw) {
		t.Fatalf("应变小: %d -> %d", len(raw), len(out))
	}
	types := chunkTypes(out)
	if types[0] != "IHDR" || types[1] != "cHRM" {
		t.Fatalf("cHRM 应紧跟 IHDR: %v", types)
	}
	for _, ty := range types {
		if ty == "tEXt" || ty == "tIME" {
			t.Fatalf("不应保留元数据块 %s: %v", ty, types)
		}
	}
	a, _ := png.Decode(bytes.NewReader(raw))
	b, _ := png.Decode(bytes.NewReader(out))
	if !samePixels(a, b) {
		t.Fatal("像素应一致")
	}
}

// 不是 PNG、数据块被截断、保留的辅助块校验失败时返回错误。
func TestOptimizeErrors(t *testing.T) {
	if _, err := optimize([]byte("GIF89a")); err == nil {
		t.Fatal("不是 PNG 应返回错误")
	}
	raw := samplePNG(t)
	if _, err := optimize(raw[:len(raw)-20]); err == nil {
		t.Fatal("截断的 PNG 应返回错误")
	}
	bad := chunk("gAMA", []byte{0, 0, 0xb1, 0x8f})
	bad[len(bad)-1] ^= 0xff
	if _, err := ancillary(samplePNG(t, bad)); err != nil {
		t.Fatalf("读取辅助块不校验 CRC: %v", err)
	}
	if _, err := insertChunks(raw, [][]byte{bad}); err == nil {
		t.Fatal("校验失败的辅助块应被拒绝")
	}
	if _, err := insertChunks([]byte("short"), [][]byte{chunk("gAMA", []byte{0, 0, 0xb1, 0x8f})}); err == nil {
		t.Fatal("缺少 IHDR 时应返回错误")
	}
}

// 像素不同或尺寸不同的图不算一致。
func TestSamePixels(t *testing.T) {
	a := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	b := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	if !samePixels(a, b) {
		t.Fatal("相同的图应一致")
	}
	b.SetNRGBA(1, 1, color.NRGBA{1, 0, 0, 0})
	if samePixels(a, b) {
		t.Fatal("全透明像素的颜色值不同也应不一致")
	}
	// 类型不同时按颜色比较
	g := image.NewGray(image.Rect(0, 0, 2, 2))
	c := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for i := range c.Pix {
		if i%4 == 3 {
			c.Pix[i] = 255
		}
	}
	if !samePixels(g, c) {
		t.Fatal("颜色相同的灰度图与 RGBA 图应一致")
	}
	g.SetGray(0, 0, color.Gray{9})
	if samePixels(g, c) {
		t.Fatal("颜色不同应不一致")
	}
	if samePixels(a, image.NewNRGBA(image.Rect(0, 0, 2, 3))) {
		t.Fatal("尺寸不同应不一致")
	}
}

// 写回文件时保持权限；已经是最优编码的文件不改动。
func TestOptimizeFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.png")
	if err := os.WriteFile(p, samplePNG(t), 0o640); err != nil {
		t.Fatal(err)
	}
	before, after, err := optimizeFile(p)
	if err != nil || after >= before {
		t.Fatalf("应压缩: %d -> %d %v", before, after, err)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0o640 {
		t.Fatalf("权限应保持: %v", st.Mode())
	}
	again, same, err := optimizeFile(p)
	if err != nil || again != same {
		t.Fatalf("再次压缩不应变化: %d -> %d %v", again, same, err)
	}
	if _, _, err := optimizeFile(filepath.Join(dir, "missing.png")); err == nil {
		t.Fatal("文件不存在应返回错误")
	}
}
