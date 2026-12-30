package geoip

import (
	"cmp"
	"fmt"
	"net/netip"
	"os"
	"slices"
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

// Label 返回「AS15169」形式的编号，未收录时为空串。
func (a ASNResult) Label() string {
	if a.Number == 0 {
		return ""
	}
	return "AS" + strconv.FormatUint(uint64(a.Number), 10)
}

// String 返回「AS15169 Google LLC」形式的编号与组织名，未收录时为「-」。
func (a ASNResult) String() string {
	if a.Number == 0 {
		return "-"
	}
	return strings.TrimSpace(a.Label() + " " + a.Org)
}

// ASNDB 是线程安全的 ASN 查询库（支持 GeoLite2-ASN 与 DB-IP ASN Lite）。
type ASNDB struct {
	mu   sync.RWMutex
	r    *maxminddb.Reader
	path string
	size int64

	// indexMu 保护检索索引。索引只供界面按编号或组织名检索，首次检索时才构建：
	// 遍历全部网段在弱设备上要数秒，启动与只做过滤的场景用不到，也省下几 MB 内存
	indexMu sync.Mutex
	// index 按编号升序排列，indexOf 为构建它时的数据库，更换数据库后据此重建
	index   []ASNResult
	indexOf *maxminddb.Reader
}

// DefaultASN 是进程级共享 ASN 库，由 Web 服务模块管理。
var DefaultASN = &ASNDB{}

type asnRecord struct {
	Number uint32 `maxminddb:"autonomous_system_number"`
	Org    string `maxminddb:"autonomous_system_organization"`
}

// buildASNIndex 遍历库中所有网段，去重提取全部 ASN 编号与组织名，按编号升序返回。
func buildASNIndex(r *maxminddb.Reader) []ASNResult {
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
	index := make([]ASNResult, 0, len(byNum))
	for num, org := range byNum {
		index = append(index, ASNResult{Number: num, Org: org})
	}
	slices.SortFunc(index, func(a, b ASNResult) int {
		return cmp.Compare(a.Number, b.Number)
	})
	return index
}

// searchIndex 返回检索索引，尚未构建或数据库已更换时重新构建。
// 构建时另开一份数据库文件遍历，不占用查询锁，进行中的请求照常查库。
func (d *ASNDB) searchIndex() []ASNResult {
	d.indexMu.Lock()
	defer d.indexMu.Unlock()
	d.mu.RLock()
	cur, path := d.r, d.path
	d.mu.RUnlock()
	if cur == nil {
		d.index, d.indexOf = nil, nil
		return nil
	}
	if d.indexOf == cur {
		return d.index
	}
	r, err := maxminddb.Open(path)
	if err != nil {
		return nil
	}
	defer r.Close()
	d.index, d.indexOf = buildASNIndex(r), cur
	return d.index
}

// Load 打开 ASN 数据库文件，成功后替换并关闭旧库。
func (d *ASNDB) Load(path string) error {
	r, err := maxminddb.Open(path)
	if err != nil {
		return fmt.Errorf("读取 ASN 数据库失败: %w", err)
	}
	st, _ := os.Stat(path)
	d.mu.Lock()
	old := d.r
	d.r = r
	d.path = path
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

// Close 关闭 ASN 数据库并释放索引。
func (d *ASNDB) Close() {
	d.mu.Lock()
	if d.r != nil {
		_ = d.r.Close()
		d.r = nil
	}
	d.size = 0
	d.mu.Unlock()
	d.indexMu.Lock()
	d.index, d.indexOf = nil, nil
	d.indexMu.Unlock()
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

// Resolve 按编号列表返回库中收录的编号与组织名，未收录的编号不出现。
func (d *ASNDB) Resolve(ids []uint32) []ASNResult {
	index := d.searchIndex()
	out := make([]ASNResult, 0, len(ids))
	seen := make(map[uint32]bool, len(ids))
	for _, n := range ids {
		if seen[n] {
			continue
		}
		seen[n] = true
		i, ok := slices.BinarySearchFunc(index, n, func(e ASNResult, n uint32) int {
			return cmp.Compare(e.Number, n)
		})
		if ok {
			out = append(out, index[i])
		}
	}
	return out
}

// Search 按编号或组织名（大小写不敏感）检索库中的全部条目，total 为库中的 ASN 总数。
// 编号前缀匹配优先于组织名包含匹配，最多返回 limit 条（默认 50，上限 200）；关键词为空时返回编号最小的若干条。
func (d *ASNDB) Search(query string, limit int) (items []ASNResult, total int) {
	if limit <= 0 {
		limit = 50
	}
	limit = min(limit, 200)
	index := d.searchIndex()
	total = len(index)
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return slices.Clone(index[:min(limit, total)]), total
	}
	qNum := strings.TrimPrefix(q, "as")
	isNumQuery := qNum != "" && isDigits(qNum)
	var byNum, byOrg []ASNResult
	for _, e := range index {
		if isNumQuery && strings.HasPrefix(strconv.FormatUint(uint64(e.Number), 10), qNum) {
			byNum = append(byNum, e)
			if len(byNum) >= limit {
				break
			}
			continue
		}
		if len(byOrg) < limit && strings.Contains(strings.ToLower(e.Org), q) {
			byOrg = append(byOrg, e)
		}
	}
	out := append(byNum, byOrg...)
	return out[:min(limit, len(out))], total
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
