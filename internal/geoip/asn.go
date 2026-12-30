package geoip

import (
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/oschwald/maxminddb-golang/v2"
)

// ASNResult 表示一个 IP 的自治系统（ASN）查询结果。
type ASNResult struct {
	Number uint32 `json:"number,omitempty"`
	Org    string `json:"org,omitempty"`
}

// asnIndexEntry 是从 mmdb 全量提取的 ASN 检索项（按编号升序排列）。
type asnIndexEntry struct {
	number   uint32
	org      string
	orgLower string
	numStr   string
}

// ASNDB 是线程安全的 ASN 查询库（支持 GeoLite2-ASN 与 DB-IP ASN Lite）。
type ASNDB struct {
	mu    sync.RWMutex
	r     *maxminddb.Reader
	size  int64
	index []asnIndexEntry
	byNum map[uint32]string
}

// DefaultASN 是进程级共享 ASN 库，由 Web 服务模块管理。
var DefaultASN = &ASNDB{}

type asnRecord struct {
	Number uint32 `maxminddb:"autonomous_system_number"`
	Org    string `maxminddb:"autonomous_system_organization"`
}

// buildASNIndex 遍历 mmdb 中所有网段，去重提取全部 ASN 编号与组织名。
func buildASNIndex(r *maxminddb.Reader) ([]asnIndexEntry, map[uint32]string) {
	byNum := make(map[uint32]string, 16384)
	for res := range r.Networks() {
		if res.Err() != nil {
			continue
		}
		var rec asnRecord
		if res.Decode(&rec) != nil || rec.Number == 0 {
			continue
		}
		org := strings.TrimSpace(rec.Org)
		if existing, ok := byNum[rec.Number]; !ok || (existing == "" && org != "") {
			byNum[rec.Number] = org
		}
	}
	index := make([]asnIndexEntry, 0, len(byNum))
	for num, org := range byNum {
		index = append(index, asnIndexEntry{
			number:   num,
			org:      org,
			orgLower: strings.ToLower(org),
			numStr:   strconv.FormatUint(uint64(num), 10),
		})
	}
	sort.Slice(index, func(i, j int) bool {
		return index[i].number < index[j].number
	})
	return index, byNum
}

// Load 打开 ASN 数据库文件并构建全量索引，成功后替换并关闭旧库。
func (d *ASNDB) Load(path string) error {
	r, err := maxminddb.Open(path)
	if err != nil {
		return fmt.Errorf("读取 ASN 数据库失败: %w", err)
	}
	st, _ := os.Stat(path)
	index, byNum := buildASNIndex(r)
	d.mu.Lock()
	old := d.r
	d.r = r
	d.index = index
	d.byNum = byNum
	d.size = 0
	if st != nil {
		d.size = st.Size()
	}
	d.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	return nil
}

// Close 关闭 ASN 数据库并清空索引。
func (d *ASNDB) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.r != nil {
		_ = d.r.Close()
		d.r = nil
	}
	d.index = nil
	d.byNum = nil
	d.size = 0
}

// Info 返回 ASN 数据库概况。
func (d *ASNDB) Info() Info {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.r == nil {
		return Info{}
	}
	m := d.r.Metadata
	return Info{Loaded: true, Type: m.DatabaseType, BuildTime: time.Unix(int64(m.BuildEpoch), 0), Size: d.size}
}

// Count 返回当前索引中的去重 ASN 总数。
func (d *ASNDB) Count() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.index)
}

// Resolve 按编号列表直接从内存索引查询真实组织名。
func (d *ASNDB) Resolve(ids []uint32) []ASNResult {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if len(ids) == 0 || d.byNum == nil {
		return nil
	}
	out := make([]ASNResult, 0, len(ids))
	seen := make(map[uint32]bool, len(ids))
	for _, n := range ids {
		if n == 0 || seen[n] {
			continue
		}
		seen[n] = true
		if org, ok := d.byNum[n]; ok {
			out = append(out, ASNResult{Number: n, Org: org})
		}
	}
	return out
}

// Search 从已加载的 ASN 数据库全量索引中检索编号或组织名（大小写不敏感）。
// 编号前缀匹配优先于组织名包含匹配，最多返回 limit 条（默认 50，上限 200）。
func (d *ASNDB) Search(query string, limit int) (items []ASNResult, total int) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	total = len(d.index)
	if total == 0 {
		return nil, 0
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		n := limit
		if n > total {
			n = total
		}
		items = make([]ASNResult, 0, n)
		for i := 0; i < n; i++ {
			items = append(items, ASNResult{Number: d.index[i].number, Org: d.index[i].org})
		}
		return items, total
	}
	qNum := strings.TrimPrefix(q, "as")
	isNumQuery := qNum != "" && isDigits(qNum)
	exactPrefix := make([]ASNResult, 0, limit)
	others := make([]ASNResult, 0, limit)
	for i := range d.index {
		e := &d.index[i]
		if isNumQuery && strings.HasPrefix(e.numStr, qNum) {
			exactPrefix = append(exactPrefix, ASNResult{Number: e.number, Org: e.org})
			if len(exactPrefix) >= limit {
				return exactPrefix, total
			}
			continue
		}
		if len(exactPrefix)+len(others) < limit {
			if strings.Contains(e.orgLower, q) || (isNumQuery && strings.Contains(e.numStr, qNum)) {
				others = append(others, ASNResult{Number: e.number, Org: e.org})
			}
		}
	}
	out := make([]ASNResult, 0, min(limit, len(exactPrefix)+len(others)))
	out = append(out, exactPrefix...)
	for i := 0; i < len(others) && len(out) < limit; i++ {
		out = append(out, others[i])
	}
	return out, total
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Lookup 返回 IP 的 ASN 编号与组织名；未加载或未收录时返回零值。
func (d *ASNDB) Lookup(addr netip.Addr) ASNResult {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.r == nil {
		return ASNResult{}
	}
	res := d.r.Lookup(addr.Unmap())
	if !res.Found() {
		return ASNResult{}
	}
	var rec asnRecord
	if res.Decode(&rec) != nil {
		return ASNResult{}
	}
	return ASNResult{Number: rec.Number, Org: rec.Org}
}

// Number 返回 IP 所属的 ASN 编号；未加载或未收录时返回 0。
func (d *ASNDB) Number(addr netip.Addr) uint32 {
	return d.Lookup(addr).Number
}
