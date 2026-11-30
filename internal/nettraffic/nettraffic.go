// Package nettraffic 按小时记录网卡的收发流量，供概览查看某一天或最近几十天的用量。
//
// 记录口径与概览一致：只统计概览展示的网卡（隐藏 docker、veth 等虚拟网卡），包含 Gately 代理之外的全部流量。
// 数据以 JSON Lines 追加到配置目录下的文件：每行一个小时桶的增量，同一小时可有多行（重启、定期写盘各追加一行），
// 加载时合并。启动与每天首次写盘时重写文件，丢弃超过保留天数的记录并合并重复小时。
package nettraffic

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	// DefaultDays 为默认保留天数
	DefaultDays = 90
	// MaxDays 为可设置的保留天数上限
	MaxDays = 365
	// hourSeconds 为一个桶的长度
	hourSeconds = 3600
	// maxLineBytes 限制单行长度，防止损坏的文件耗尽内存
	maxLineBytes = 1 << 20
)

// flushInterval 为有新增量时追加写盘的最短间隔。间隔不宜太短：路由器闪存上频繁写入会加速磨损。
// 声明为变量便于测试调小。
var flushInterval = 10 * time.Minute

// Counter 是一块网卡的累计收发字节（系统自开机以来的计数）。
type Counter struct {
	Rx uint64
	Tx uint64
}

// bucket 是一个小时内各网卡的收发字节，值为 [Rx, Tx]。
type bucket map[string][2]uint64

// line 是落盘文件中的一行。
type line struct {
	T int64                `json:"t"`
	N map[string][2]uint64 `json:"n"`
}

// Recorder 累加各网卡的流量增量。并发安全。
type Recorder struct {
	mu   sync.Mutex
	path string
	days int
	warn func(format string, args ...any)

	// prev 为各网卡上一次的累计值，用于求增量；没有上一次时（首次出现）不计增量
	prev map[string]Counter
	// hours 为全部保留的小时桶，键为小时起点的 Unix 秒
	hours map[int64]bucket
	// pending 为尚未写盘的增量
	pending   map[int64]bucket
	lastFlush time.Time
	compacted time.Time
	fileSize  int64
	saveErr   string
	// noRewrite 为启动时读取已有文件失败（权限、I/O 错误等）：此后只追加、不整理重写，
	// 避免用只读到一部分（或为空）的内存数据覆盖原文件
	noRewrite bool
}

// New 创建记录器并加载 path 中已有的记录；path 为空时只在内存中记录。days 为保留天数，0 表示默认值。
func New(path string, days int, warn func(format string, args ...any)) *Recorder {
	r := &Recorder{path: path, warn: warn, prev: map[string]Counter{}, hours: map[int64]bucket{}, pending: map[int64]bucket{}}
	r.days = clampDays(days)
	r.load(time.Now())
	return r
}

func clampDays(d int) int {
	if d <= 0 {
		return DefaultDays
	}
	if d > MaxDays {
		return MaxDays
	}
	return d
}

// SetDays 修改保留天数，超出的旧记录在下次整理文件时清理。
func (r *Recorder) SetDays(days int) {
	r.mu.Lock()
	r.days = clampDays(days)
	r.mu.Unlock()
}

// ResetBaseline 丢弃各网卡的上一次累计值。停止记录期间调用，恢复后的第一次采样只建立基准，
// 避免把停止期间产生的流量算进恢复后的那一刻。
func (r *Recorder) ResetBaseline() {
	r.mu.Lock()
	r.prev = map[string]Counter{}
	r.mu.Unlock()
}

// hourOf 返回 t 所在小时桶的起点（Unix 秒）。按 UTC 对齐，与本地时区设置无关。
func hourOf(t time.Time) int64 {
	return floorHour(t.Unix())
}

func floorHour(u int64) int64 {
	return u - ((u%hourSeconds)+hourSeconds)%hourSeconds
}

// Sample 用最新的累计值更新记录。cur 为空（读取失败或平台不支持）时保持原状。
// 累计值变小说明系统重启或网卡重建，此时把新值整体计为增量；首次出现的网卡只建立基准。
func (r *Recorder) Sample(now time.Time, cur map[string]Counter) {
	if len(cur) == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	h := hourOf(now)
	for name, c := range cur {
		p, ok := r.prev[name]
		if !ok {
			continue
		}
		rx, tx := c.Rx, c.Tx
		if c.Rx >= p.Rx {
			rx = c.Rx - p.Rx
		}
		if c.Tx >= p.Tx {
			tx = c.Tx - p.Tx
		}
		if rx == 0 && tx == 0 {
			continue
		}
		addTo(r.hours, h, name, rx, tx)
		addTo(r.pending, h, name, rx, tx)
	}
	// 只保留当前仍存在的网卡：网卡消失后再出现按首次出现处理，不把消失期间的计数算进来
	r.prev = make(map[string]Counter, len(cur))
	for name, c := range cur {
		r.prev[name] = c
	}
	if len(r.pending) > 0 && now.Sub(r.lastFlush) >= flushInterval {
		r.flushLocked(now)
	}
}

func addTo(m map[int64]bucket, h int64, name string, rx, tx uint64) {
	b := m[h]
	if b == nil {
		b = bucket{}
		m[h] = b
	}
	v := b[name]
	v[0] += rx
	v[1] += tx
	b[name] = v
}

// Flush 立即写盘。程序退出时调用。
func (r *Recorder) Flush() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.flushLocked(time.Now())
}

// flushLocked 追加未写盘的增量；距上次整理超过一天时顺带重写整个文件。
func (r *Recorder) flushLocked(now time.Time) {
	r.lastFlush = now
	if r.path == "" {
		r.pending = map[int64]bucket{}
		return
	}
	if now.Sub(r.compacted) >= 24*time.Hour && !r.noRewrite {
		r.pruneLocked(now)
		if err := r.rewriteLocked(); err != nil {
			r.fail(err)
			return
		}
		r.compacted = now
		r.pending = map[int64]bucket{}
		return
	}
	if len(r.pending) == 0 {
		return
	}
	var buf bytes.Buffer
	for _, h := range sortedHours(r.pending) {
		b, _ := json.Marshal(line{T: h, N: r.pending[h]})
		buf.Write(b)
		buf.WriteByte('\n')
	}
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		r.fail(err)
		return
	}
	var before int64 = -1
	if fi, serr := f.Stat(); serr == nil {
		before = fi.Size()
	}
	n, err := f.Write(buf.Bytes())
	if err != nil && n > 0 && before >= 0 {
		// 只写进去一部分（如磁盘满）：截回写入前的长度，避免下次整段重写时重复记账、半行与下一行粘连
		_ = f.Truncate(before)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		r.fail(err)
		return
	}
	r.fileSize += int64(n)
	r.saveErr = ""
	r.pending = map[int64]bucket{}
}

func (r *Recorder) fail(err error) {
	r.saveErr = err.Error()
	if r.warn != nil {
		r.warn("网卡流量统计写盘失败: %v", err)
	}
}

// pruneLocked 丢弃超过保留天数的小时桶。
func (r *Recorder) pruneLocked(now time.Time) {
	cutoff := now.Unix() - int64(r.days)*86400
	for h := range r.hours {
		if h < cutoff {
			delete(r.hours, h)
		}
	}
}

// rewriteLocked 把内存中的全部小时桶合并后原子地重写到文件。
func (r *Recorder) rewriteLocked() error {
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	for _, h := range sortedHours(r.hours) {
		b, _ := json.Marshal(line{T: h, N: r.hours[h]})
		buf.Write(b)
		buf.WriteByte('\n')
	}
	tmp := r.path + ".tmp"
	// 先写临时文件并 fsync 再改名：断电时不会留下 0 字节文件把历史清空
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(buf.Bytes())
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, r.path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	r.fileSize = int64(buf.Len())
	r.saveErr = ""
	return nil
}

func sortedHours(m map[int64]bucket) []int64 {
	hs := make([]int64, 0, len(m))
	for h := range m {
		hs = append(hs, h)
	}
	sort.Slice(hs, func(i, j int) bool { return hs[i] < hs[j] })
	return hs
}

// loadLine 解析一行并合并到内存；损坏的行忽略。
func (r *Recorder) loadLine(b []byte) {
	var l line
	if json.Unmarshal(bytes.TrimSpace(b), &l) != nil || l.T <= 0 {
		return
	}
	for name, v := range l.N {
		addTo(r.hours, floorHour(l.T), name, v[0], v[1])
	}
}

// load 读取已有记录并合并同一小时的多行，损坏的行跳过。
func (r *Recorder) load(now time.Time) {
	if r.path == "" {
		return
	}
	f, err := os.Open(r.path)
	if err != nil {
		if !os.IsNotExist(err) {
			// 文件存在但读不了：不能整理重写，否则会用空数据覆盖历史
			r.noRewrite = true
			r.fail(err)
		}
		return
	}
	defer f.Close()
	rd := bufio.NewReaderSize(f, 64<<10)
	var cur []byte
	skipping := false
	for {
		part, err := rd.ReadSlice('\n')
		switch {
		case err == bufio.ErrBufferFull:
			// 行比缓冲区长：继续拼接，超过上限的行整行跳过（损坏的文件不会耗尽内存，也不会截断后面的记录）
			if !skipping {
				cur = append(cur, part...)
				if len(cur) > maxLineBytes {
					cur, skipping = nil, true
				}
			}
			continue
		case err != nil && err != io.EOF:
			// I/O 错误：已读到的部分可用，但不能据此重写文件
			r.noRewrite = true
			r.fail(err)
			return
		}
		if !skipping {
			r.loadLine(append(cur, part...))
		}
		cur, skipping = cur[:0], false
		if err == io.EOF {
			break
		}
	}
	// 启动时整理一次：丢弃过期记录并合并重复小时
	r.pruneLocked(now)
	if err := r.rewriteLocked(); err != nil {
		r.fail(err)
		return
	}
	r.compacted = now
}

// Info 是存储状态。
type Info struct {
	Days      int    `json:"days"`
	FileBytes int64  `json:"fileBytes"`
	Error     string `json:"error,omitempty"`
}

// Info 返回存储状态。
func (r *Recorder) Info() Info {
	r.mu.Lock()
	defer r.mu.Unlock()
	return Info{Days: r.days, FileBytes: r.fileSize, Error: r.saveErr}
}

// Clear 清空全部记录并删除文件。
func (r *Recorder) Clear() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hours = map[int64]bucket{}
	r.pending = map[int64]bucket{}
	r.fileSize = 0
	if r.path == "" {
		return nil
	}
	if err := os.Remove(r.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
