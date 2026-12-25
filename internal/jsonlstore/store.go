// Package jsonlstore 提供按天分片、带留存上限的 JSON Lines 追加存储。
//
// 记录写入 dir/<prefix>-YYYYMMDD.jsonl，单个分片超过 ChunkBytes 后改写 <prefix>-YYYYMMDD-<n>.jsonl。
// 超过 MaxDays 天的分片、以及总大小超过 MaxBytes 时最旧的分片会被删除（当前正在写的分片除外）。
// 故障时间线与可用性监控的采样记录都用它保存，配置仍然是 config 包里的明文 JSON。
package jsonlstore

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Options 是留存参数，零值字段使用默认值。
type Options struct {
	// MaxDays 为保留的天数（按分片文件名中的日期判断），默认 30
	MaxDays int
	// MaxBytes 为全部分片的总大小上限，默认 32 MiB
	MaxBytes int64
	// ChunkBytes 为单个分片的大小上限，默认 MaxBytes/8 且不小于 64 KiB
	ChunkBytes int64
}

func (o *Options) fill() {
	if o.MaxDays <= 0 {
		o.MaxDays = 30
	}
	if o.MaxBytes <= 0 {
		o.MaxBytes = 32 << 20
	}
	if o.ChunkBytes <= 0 {
		o.ChunkBytes = o.MaxBytes / 8
	}
	if o.ChunkBytes < 64<<10 {
		o.ChunkBytes = 64 << 10
	}
	if o.ChunkBytes > o.MaxBytes {
		o.ChunkBytes = o.MaxBytes
	}
}

// Store 是一个追加存储，可被多个协程并发使用。
type Store struct {
	dir    string
	prefix string
	mu     sync.Mutex
	opt    Options
	// now 允许测试替换当前时间
	now func() time.Time
	// cur 为当前写入的分片文件名（不含目录）与已知大小
	cur     string
	curSize int64
	// lastPrune 为上次清理过期分片的日期（YYYYMMDD），每天至少清理一次
	lastPrune string
}

// chunk 是一个分片文件。
type chunk struct {
	name string
	day  string
	seq  int
	size int64
}

// Open 打开（必要时创建）目录 dir 下以 prefix 命名的存储。prefix 只能包含小写字母、数字与短横线。
func Open(dir, prefix string, opt Options) (*Store, error) {
	if prefix == "" || strings.ContainsAny(prefix, "/\\. ") {
		return nil, fmt.Errorf("jsonlstore: 非法前缀 %q", prefix)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	opt.fill()
	s := &Store{dir: dir, prefix: prefix, opt: opt, now: time.Now}
	return s, nil
}

// SetOptions 修改留存参数，下次写入时按新参数清理。
func (s *Store) SetOptions(opt Options) {
	opt.fill()
	s.mu.Lock()
	s.opt = opt
	s.lastPrune = ""
	s.mu.Unlock()
}

// Options 返回当前留存参数（已补全默认值）。
func (s *Store) Options() Options {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opt
}

// SetClock 替换当前时间来源，仅供测试使用。
func (s *Store) SetClock(now func() time.Time) {
	s.mu.Lock()
	s.now = now
	s.mu.Unlock()
}

// Append 把 v 序列化为一行追加写入。写入失败返回错误，调用方通常只记录日志。
func (s *Store) Append(v any) error {
	line, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if bytes.IndexByte(line, '\n') >= 0 {
		return errors.New("jsonlstore: 记录含换行")
	}
	line = append(line, '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	day := now.Format("20060102")
	if err := s.pickChunkLocked(day, int64(len(line))); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(s.dir, s.cur), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	n, werr := f.Write(line)
	cerr := f.Close()
	s.curSize += int64(n)
	if werr != nil {
		return werr
	}
	if cerr != nil {
		return cerr
	}
	if s.lastPrune != day {
		s.lastPrune = day
		s.pruneLocked(now)
	}
	return nil
}

// pickChunkLocked 选出本次写入的分片：日期变化或当前分片写满时换到新分片，并按总大小清理。
func (s *Store) pickChunkLocked(day string, need int64) error {
	if s.cur != "" && strings.HasPrefix(s.cur, s.prefix+"-"+day) && s.curSize+need <= s.opt.ChunkBytes {
		return nil
	}
	// 进程重启或日期变化：从磁盘找到当天最后一个分片继续写
	chunks := s.listLocked()
	seq := 0
	for _, c := range chunks {
		if c.day == day && c.seq >= seq {
			seq = c.seq
			s.cur, s.curSize = c.name, c.size
		}
	}
	if s.cur == "" || !strings.HasPrefix(s.cur, s.prefix+"-"+day) {
		s.cur, s.curSize = s.chunkName(day, 0), 0
	} else if s.curSize+need > s.opt.ChunkBytes && s.curSize > 0 {
		s.cur, s.curSize = s.chunkName(day, seq+1), 0
	}
	// 为当前分片预留写满所需的空间，先按上限删掉最旧的分片，保证总大小始终不超过 MaxBytes
	s.enforceSizeLocked(s.opt.ChunkBytes - s.curSize)
	return nil
}

func (s *Store) chunkName(day string, seq int) string {
	if seq == 0 {
		return s.prefix + "-" + day + ".jsonl"
	}
	return s.prefix + "-" + day + "-" + strconv.Itoa(seq) + ".jsonl"
}

// listLocked 列出全部分片，按时间从旧到新排序。
func (s *Store) listLocked() []chunk {
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	var out []chunk
	for _, e := range ents {
		c, ok := s.parseName(e.Name())
		if !ok || e.IsDir() {
			continue
		}
		if info, err := e.Info(); err == nil {
			c.size = info.Size()
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].day != out[j].day {
			return out[i].day < out[j].day
		}
		return out[i].seq < out[j].seq
	})
	return out
}

// parseName 解析分片文件名，不属于本存储的文件返回 false。
func (s *Store) parseName(name string) (chunk, bool) {
	rest, ok := strings.CutPrefix(name, s.prefix+"-")
	if !ok {
		return chunk{}, false
	}
	rest, ok = strings.CutSuffix(rest, ".jsonl")
	if !ok || len(rest) < 8 {
		return chunk{}, false
	}
	day := rest[:8]
	if _, err := time.Parse("20060102", day); err != nil {
		return chunk{}, false
	}
	c := chunk{name: name, day: day}
	if len(rest) > 8 {
		if rest[8] != '-' {
			return chunk{}, false
		}
		n, err := strconv.Atoi(rest[9:])
		if err != nil || n <= 0 {
			return chunk{}, false
		}
		c.seq = n
	}
	return c, true
}

// enforceSizeLocked 删除最旧的分片，直到总大小加上即将写入的 extra 不超过上限；当前分片不删除。
func (s *Store) enforceSizeLocked(extra int64) {
	chunks := s.listLocked()
	var total int64
	for _, c := range chunks {
		total += c.size
	}
	for _, c := range chunks {
		if total+extra <= s.opt.MaxBytes {
			return
		}
		if c.name == s.cur {
			continue
		}
		if os.Remove(filepath.Join(s.dir, c.name)) == nil {
			total -= c.size
		}
	}
}

// pruneLocked 删除早于保留天数的分片。
func (s *Store) pruneLocked(now time.Time) {
	cutoff := now.AddDate(0, 0, -s.opt.MaxDays+1).Format("20060102")
	for _, c := range s.listLocked() {
		if c.day < cutoff && c.name != s.cur {
			_ = os.Remove(filepath.Join(s.dir, c.name))
		}
	}
}

// Prune 立即按天数与总大小清理，用于修改留存参数后或定期维护。
func (s *Store) Prune() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(s.now())
	s.enforceSizeLocked(0)
}

// Size 返回全部分片的总字节数。
func (s *Store) Size() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var total int64
	for _, c := range s.listLocked() {
		total += c.size
	}
	return total
}

// Clear 删除全部分片。
func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var first error
	for _, c := range s.listLocked() {
		if err := os.Remove(filepath.Join(s.dir, c.name)); err != nil && first == nil {
			first = err
		}
	}
	s.cur, s.curSize = "", 0
	return first
}

// minDayLocked 返回 since 所在日期的分片名前缀。分片按写入时钟所在时区的日期命名，
// since 先换算到同一时区，避免调用方传入 UTC 等其他时区的时间时跳过前一天的分片。
func (s *Store) minDayLocked(since time.Time) string {
	if since.IsZero() {
		return ""
	}
	return since.In(s.now().Location()).Format("20060102")
}

// ErrStop 由 Scan 的回调返回，表示提前结束扫描（Scan 本身返回 nil）。
var ErrStop = errors.New("jsonlstore: stop")

// Scan 从新到旧逐行回调 fn，since 非零时跳过日期早于 since 所在日期的分片（行内时间由调用方自行判断）。
// 解析失败的行跳过。fn 返回 ErrStop 时提前结束。扫描期间不持有写锁，只在列出分片时短暂加锁，正在写入的半行会跳过。
func (s *Store) Scan(since time.Time, fn func(line []byte) error) error {
	s.mu.Lock()
	chunks := s.listLocked()
	minDay := s.minDayLocked(since)
	s.mu.Unlock()
	for i := len(chunks) - 1; i >= 0; i-- {
		c := chunks[i]
		if minDay != "" && c.day < minDay {
			break
		}
		data, err := os.ReadFile(filepath.Join(s.dir, c.name))
		if err != nil {
			continue
		}
		// 每行写入时都以换行结尾，最后一个换行之后的内容是正在写入的半行，等写完后再读
		lines := bytes.Split(data[:bytes.LastIndexByte(data, '\n')+1], []byte{'\n'})
		for j := len(lines) - 1; j >= 0; j-- {
			ln := bytes.TrimSpace(lines[j])
			if len(ln) == 0 {
				continue
			}
			if err := fn(ln); err != nil {
				if errors.Is(err, ErrStop) {
					return nil
				}
				return err
			}
		}
	}
	return nil
}

// splitCompleteLines 与 bufio.ScanLines 相同，但丢弃文件末尾没有换行的半行（正在写入）。
func splitCompleteLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && bytes.IndexByte(data, '\n') < 0 {
		return len(data), nil, nil
	}
	return bufio.ScanLines(data, atEOF)
}

// ScanForward 从旧到新逐行回调 fn，since 非零时跳过日期早于 since 所在日期的分片。用于启动时恢复近期数据。
func (s *Store) ScanForward(since time.Time, fn func(line []byte) error) error {
	s.mu.Lock()
	chunks := s.listLocked()
	minDay := s.minDayLocked(since)
	s.mu.Unlock()
	for _, c := range chunks {
		if minDay != "" && c.day < minDay {
			continue
		}
		f, err := os.Open(filepath.Join(s.dir, c.name))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		sc.Split(splitCompleteLines)
		for sc.Scan() {
			ln := bytes.TrimSpace(sc.Bytes())
			if len(ln) == 0 {
				continue
			}
			if err := fn(ln); err != nil {
				f.Close()
				if errors.Is(err, ErrStop) {
					return nil
				}
				return err
			}
		}
		f.Close()
	}
	return nil
}
