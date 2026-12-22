// Package crud 为"有序规则列表"类配置提供通用的增删改查、启停与排序接口。
//
// 各模块只需提供取 key/启用字段的访问器、校验函数和变更回调，即可获得一致的 REST 接口：
//
//	GET    /<path>               列表
//	POST   /<path>               新增
//	POST   /<path>/{key}/copy    以已有条目为模板新增（复制），仍为占位符的密钥沿用模板的值
//	PUT    /<path>/{key}         修改
//	DELETE /<path>/{key}         删除
//	PUT    /<path>/{key}/enable  启停，body {"enable": bool}
//	PUT    /<path>-order         排序，body {"keys": [...]}
//	PUT    /<path>-group         批量设置分组，body {"keys": [...], "group": "..."}（仅在提供 Group 时注册）
//	PUT    /<path>-enable        批量启停，body {"keys": [...], "enable": bool}，全部成功才保存
//	POST   /<path>-delete        批量删除，body {"keys": [...]}，任一条目拒绝删除时都不删
//	GET    /<path>/{key}/secrets 查看条目中被脱敏的密钥明文（仅在提供 Secrets 时注册）
package crud

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/module"
)

// Collection 管理一个 []T 列表。Mu 与模块共享，回调在持锁状态下执行。
type Collection[T any] struct {
	Mu    *sync.Mutex
	Items *[]T
	// Save 持久化整个模块配置
	Save func() error
	// Key 与 Enabled 返回字段指针，用于读写
	Key     func(*T) *string
	Enabled func(*T) *bool
	// Validate 校验并规范化输入，在持锁状态下调用（新增、修改、复制均如此），不要在其中再次加 Mu
	Validate func(*T) error
	// Check 在持锁状态下做依赖其他配置的校验，例如引用的条目是否存在；在 Validate 之后调用，可为 nil
	Check func(*T) error
	// CheckEnable 在启用条目时（单个与批量启用）持锁调用，此时条目及同批要启用的条目都已标记为启用，
	// 用于检查“同时启用的条目之间不能冲突”一类规则；返回错误时撤销本次启用并拒绝。停用不调用；可为 nil
	CheckEnable func(*T) error
	// Merge 在修改时合并旧值，例如保留被脱敏的密钥；可为 nil
	Merge func(old, updated *T)
	// View 把条目转换为输出结构（附加运行状态、脱敏）；可为 nil
	View func(*T) any
	// Changed 在条目新增、修改、启停后调用，用于重启运行实例
	Changed func(key string)
	// Removed 在条目删除后调用
	Removed func(key string)
	// BeforeRemove 在删除前调用（持锁），返回错误时拒绝删除，例如条目仍被引用；可为 nil
	BeforeRemove func(it *T) error
	// Secrets 返回条目中被脱敏字段的明文（字段名 → 值），供管理界面“显示密码”使用；可为 nil。
	// 接口路径含 secrets 片段，按写权限鉴权，只读账号与只读令牌无法调用
	Secrets func(it *T) map[string]string
	// SecretsGuard 在查看密钥明文前调用（未持锁），返回 false 时已写入响应并拒绝，
	// 例如 Web 终端要求先通过二次验证；可为 nil
	SecretsGuard func(w http.ResponseWriter, r *http.Request) bool
	// Max 为条目数量上限，只在新增时检查，0 表示不限
	Max int
	// Group 返回条目的分组字段指针；提供时注册批量设置分组接口。分组只影响管理界面的展示，
	// 修改分组不调用 Changed，不会重启运行实例；可为 nil
	Group func(*T) *string
	// Copy 在复制条目（以已有条目为模板新增）时调用（持锁），src 为模板条目，dst 为客户端提交的新条目：
	// 把 dst 中仍为占位符的密钥恢复为模板的值，使密钥不必经过浏览器；并清除不应随复制带走的系统维护字段，
	// 例如已签发的证书、下载记录。只读取 src，不要让 dst 与 src 共用切片或映射；可为 nil
	Copy func(src, dst *T)
	// Authorize 在新增、复制、修改的校验之后（持锁）调用，按请求身份检查本次改动是否允许，返回错误时以 403 拒绝：
	// 例如某些设置只允许登录会话开启。old 为修改前的条目，新增与复制时为 nil（副本按新条目处理）；可为 nil
	Authorize func(r *http.Request, old, it *T) error

	// viewOnly 为 View 输出结构比条目多出的顶层 JSON 键（运行状态、统计等只读展示字段），首次需要时按类型计算后缓存；
	// viewOnlyDone 表示已计算。均由 Mu 保护
	viewOnly     map[string]bool
	viewOnlyDone bool
}

// MaxGroupLen 为分组名称的最大字符数。
const MaxGroupLen = 64

// NormalizeGroup 去掉分组名称首尾空白并校验长度，留空表示未分组。
func NormalizeGroup(g *string) error {
	*g = strings.TrimSpace(*g)
	if utf8.RuneCountInString(*g) > MaxGroupLen {
		return fmt.Errorf("分组名称不能超过 %d 个字符", MaxGroupLen)
	}
	return nil
}

// AssignKeys 为 n 个子条目中没有 key 或 key 重复的分配新 key（prefix 加序号，冲突时追加下划线），
// 用于监听中的站点、DDNS 任务中的记录等嵌套列表。先登记全部已有 key 再分配，插在列表中间的新条目
// （例如复制出的条目）不会抢走后面已有条目的 key；重复时保留第一个，后面的重新分配。
func AssignKeys(n int, key func(i int) *string, prefix string) {
	used := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		if k := *key(i); k != "" {
			used[k] = true
		}
	}
	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		k := key(i)
		if *k != "" && !seen[*k] {
			seen[*k] = true
			continue
		}
		nk := fmt.Sprintf("%s%d", prefix, i+1)
		for used[nk] {
			nk += "_"
		}
		*k = nk
		used[nk] = true
		seen[nk] = true
	}
}

// NewKey 生成随机 key。
func NewKey() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Find 返回 key 对应条目的指针，调用方需持有 Mu。
func (c *Collection[T]) Find(key string) *T {
	for i := range *c.Items {
		if *c.Key(&(*c.Items)[i]) == key {
			return &(*c.Items)[i]
		}
	}
	return nil
}

// Register 在 path 下注册全部接口。处理逻辑与条目类型无关，见 engine。
func (c *Collection[T]) Register(r module.Router, path string) {
	e := &engine{o: c}
	e.register(r, path, new(T), []T{})
}

// MaxBatch 为一次批量操作最多处理的条目数，避免一次请求长时间占用模块锁与反复重启实例。
const MaxBatch = 500

// BatchKeys 校验批量操作的 key 列表：不能为空、不超过 MaxBatch，去重并保持原有顺序。
func BatchKeys(keys []string) ([]string, error) {
	// 先按原始数量粗略限制（允许一定的重复），避免超大请求体占用 CPU 与内存
	if len(keys) > MaxBatch*2 {
		return nil, fmt.Errorf("一次最多操作 %d 个条目", MaxBatch)
	}
	var out []string
	seen := map[string]bool{}
	for _, k := range keys {
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("请选择要操作的条目")
	}
	if len(out) > MaxBatch {
		return nil, fmt.Errorf("一次最多操作 %d 个条目", MaxBatch)
	}
	return out, nil
}

// SecretMask 是 API 输出中替代真实密钥的占位符。客户端原样提交时服务端保留旧值。
const SecretMask = "********"

// Mask 返回脱敏后的值。
func Mask(s string) string {
	if s == "" {
		return ""
	}
	return SecretMask
}

// SecretsHandler 返回查看单例设置中密钥明文的接口处理函数，get 在持有 mu 时调用。
// 注册路径须以 /secrets 结尾，使其按写权限鉴权（见 apitoken.Required）。
func SecretsHandler(mu *sync.Mutex, get func() map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		httpx.OK(w, get())
	}
}

// KeepSecret 若新值为占位符则恢复旧值。
func KeepSecret(old string, updated *string) {
	if *updated == SecretMask {
		*updated = old
	}
}

// KeepSecrets 把列表中仍为占位符的密钥恢复为原值，用于按名称区分、没有独立 ID 的用户列表。
// 先按去空白后的名称匹配；找不到时视为改名，取同一位置的原条目，但要求条目数量不变且该原条目的名称
// 不在新列表中，避免调换顺序或删除条目时取错。仍匹配不上的占位符被清空，交由校验报错。
func KeepSecrets[T any](old, updated []T, name func(*T) string, secret func(*T) *string) {
	byName := map[string]string{}
	for i := range old {
		byName[strings.TrimSpace(name(&old[i]))] = *secret(&old[i])
	}
	newNames := map[string]bool{}
	for i := range updated {
		newNames[strings.TrimSpace(name(&updated[i]))] = true
	}
	for i := range updated {
		u := &updated[i]
		if *secret(u) != SecretMask {
			continue
		}
		prev, ok := byName[strings.TrimSpace(name(u))]
		if !ok && len(old) == len(updated) && !newNames[strings.TrimSpace(name(&old[i]))] {
			prev = *secret(&old[i])
		}
		KeepSecret(prev, secret(u))
	}
}
