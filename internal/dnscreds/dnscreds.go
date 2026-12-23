// Package dnscreds 保存可被 DDNS 任务与 ACME 证书共用的 DNS 服务商凭据。
//
// 凭据列表属于应用本身（接口 /api/dnscreds/credentials，配置文件 dnscreds.json），DDNS 模块关闭时证书也能使用。
// 任务与证书以 credentialKey 引用凭据，每次使用时按 key 解析出服务商与凭据，修改凭据后引用方随即生效。
//
// 锁的顺序：模块持自身的锁调用 Lookup、Resolve（模块锁 → 注册表锁）；注册表持锁时只读取模块经 SetUsers
// 登记的引用快照（叶子锁），凭据变化的通知在新的 goroutine 中执行，从不在持锁时回调模块。
package dnscreds

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/dnsprovider"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/module"
)

// FileName 为配置文件名（不含扩展名）。
const FileName = "dnscreds"

const (
	maxItems     = 200
	maxNameLen   = 64
	maxRemarkLen = 200
)

// ErrNotFound 表示引用的凭据不存在。
var ErrNotFound = errors.New("引用的 DNS 服务商凭据不存在，请重新选择")

// Credential 是一份 DNS 服务商凭据。
type Credential struct {
	Key         string                  `json:"key"`
	Name        string                  `json:"name"`
	Provider    string                  `json:"provider"`
	Credentials dnsprovider.Credentials `json:"credentials"`
	Remark      string                  `json:"remark"`
	// Enable 为复用通用接口保留，凭据始终可用
	Enable bool `json:"enable"`
}

// User 是引用某份凭据的对象。
type User struct {
	// Module 为引用方模块：ddns 或 ssl
	Module string `json:"module"`
	Key    string `json:"key"`
	Name   string `json:"name"`
}

// View 是接口输出的凭据：密钥脱敏，并附上引用它的对象。
type View struct {
	Credential
	Users []User `json:"users"`
}

type fileConfig struct {
	Credentials []Credential `json:"credentials"`
}

// Registry 保存凭据列表。
type Registry struct {
	mu    sync.Mutex
	store *config.Store
	cfg   fileConfig

	// usersMu 保护 users，是叶子锁：持有时不再获取其他锁
	usersMu sync.Mutex
	// users 为各模块登记的引用：模块 ID → 凭据 key → 引用对象
	users map[string]map[string][]User

	subMu sync.Mutex
	subs  []func(key string)
}

// New 创建空的注册表。
func New() *Registry {
	return &Registry{users: map[string]map[string][]User{}}
}

// Default 是进程内唯一的注册表，由应用在初始化模块前以配置目录初始化。
var Default = New()

// Init 从配置目录读取凭据。以同一个配置目录重复调用时不重新读取；换了配置目录（测试中）时重新读取，
// 并清空旧模块登记的引用与订阅。
func (r *Registry) Init(store *config.Store) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.store == store && store != nil {
		return nil
	}
	cfg := fileConfig{}
	if _, err := store.Load(FileName, &cfg); err != nil {
		return err
	}
	if cfg.Credentials == nil {
		cfg.Credentials = []Credential{}
	}
	for i := range cfg.Credentials {
		cfg.Credentials[i].Enable = true
	}
	r.store, r.cfg = store, cfg
	r.usersMu.Lock()
	r.users = map[string]map[string][]User{}
	r.usersMu.Unlock()
	r.subMu.Lock()
	r.subs = nil
	r.subMu.Unlock()
	return nil
}

// Lookup 返回凭据的名称与服务商，不含密钥。
func (r *Registry) Lookup(key string) (name, provider string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.findLocked(key)
	if c == nil {
		return "", "", false
	}
	return c.Name, c.Provider, true
}

// Resolve 返回凭据的服务商与凭据副本，供调用服务商接口时使用。
func (r *Registry) Resolve(key string) (string, dnsprovider.Credentials, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.findLocked(key)
	if c == nil {
		return "", dnsprovider.Credentials{}, ErrNotFound
	}
	cred := c.Credentials
	if c.Credentials.Extra != nil {
		cred.Extra = make(map[string]string, len(c.Credentials.Extra))
		for k, v := range c.Credentials.Extra {
			cred.Extra[k] = v
		}
	}
	return c.Provider, cred, nil
}

// SetUsers 登记模块 mod 当前对凭据的引用（凭据 key → 引用对象），替换该模块之前登记的全部引用。
// 模块在加载与每次保存配置后调用，可以在持有模块锁时调用。
func (r *Registry) SetUsers(mod string, refs map[string][]User) {
	r.usersMu.Lock()
	defer r.usersMu.Unlock()
	r.users[mod] = refs
}

// Subscribe 登记凭据修改后的回调（参数为凭据 key），回调在新的 goroutine 中执行，可以获取模块锁。
func (r *Registry) Subscribe(fn func(key string)) {
	r.subMu.Lock()
	defer r.subMu.Unlock()
	r.subs = append(r.subs, fn)
}

func (r *Registry) notify(key string) {
	r.subMu.Lock()
	subs := slices.Clone(r.subs)
	r.subMu.Unlock()
	for _, fn := range subs {
		go fn(key)
	}
}

// usersOf 返回引用凭据 key 的对象，按模块、名称排序。
func (r *Registry) usersOf(key string) []User {
	r.usersMu.Lock()
	defer r.usersMu.Unlock()
	out := []User{}
	for _, refs := range r.users {
		out = append(out, refs[key]...)
	}
	slices.SortFunc(out, func(a, b User) int {
		if c := strings.Compare(a.Module, b.Module); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

func (r *Registry) findLocked(key string) *Credential {
	if key == "" {
		return nil
	}
	for i := range r.cfg.Credentials {
		if r.cfg.Credentials[i].Key == key {
			return &r.cfg.Credentials[i]
		}
	}
	return nil
}

// Create 校验并新增一份凭据，返回分配了 key 的凭据；供导入等非接口调用与测试使用。
func (r *Registry) Create(c Credential) (Credential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.cfg.Credentials) >= maxItems {
		return Credential{}, fmt.Errorf("最多只能添加 %d 条", maxItems)
	}
	c.Key = ""
	if err := c.Validate(); err != nil {
		return Credential{}, err
	}
	if err := r.checkLocked(&c); err != nil {
		return Credential{}, err
	}
	c.Key = crud.NewKey()
	r.cfg.Credentials = append(r.cfg.Credentials, c)
	if err := r.saveLocked(); err != nil {
		r.cfg.Credentials = r.cfg.Credentials[:len(r.cfg.Credentials)-1]
		return Credential{}, err
	}
	return c, nil
}

func (r *Registry) saveLocked() error {
	return r.store.Save(FileName, r.cfg)
}

// Validate 校验凭据并补全默认值。
func (c *Credential) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return errors.New("名称不能为空")
	}
	if utf8.RuneCountInString(c.Name) > maxNameLen {
		return fmt.Errorf("名称不能超过 %d 个字符", maxNameLen)
	}
	c.Remark = strings.TrimSpace(c.Remark)
	if utf8.RuneCountInString(c.Remark) > maxRemarkLen {
		return fmt.Errorf("备注不能超过 %d 个字符", maxRemarkLen)
	}
	meta, ok := dnsprovider.Lookup(c.Provider)
	if !ok {
		return fmt.Errorf("不支持的 DNS 服务商 %q", c.Provider)
	}
	c.Credentials.ID = strings.TrimSpace(c.Credentials.ID)
	if meta.SecretLabel != "" && strings.TrimSpace(c.Credentials.Secret) == "" {
		return fmt.Errorf("请填写%s", meta.SecretLabel)
	}
	// 只保留服务商定义的附加参数，切换服务商后旧服务商的参数不残留
	if len(c.Credentials.Extra) > 0 {
		extra := map[string]string{}
		for _, f := range meta.Extra {
			if v, ok := c.Credentials.Extra[f.Key]; ok && v != "" {
				extra[f.Key] = v
			}
		}
		c.Credentials.Extra = nil
		if len(extra) > 0 {
			c.Credentials.Extra = extra
		}
	}
	c.Enable = true
	return nil
}

// checkLocked 检查名称不重复；被引用的凭据不能更换服务商（引用方的记录、线路等设置按服务商保存）。
func (r *Registry) checkLocked(c *Credential) error {
	for i := range r.cfg.Credentials {
		o := &r.cfg.Credentials[i]
		if o.Key != c.Key && strings.EqualFold(o.Name, c.Name) {
			return fmt.Errorf("名称 %q 已被使用", c.Name)
		}
	}
	if old := r.findLocked(c.Key); old != nil && old.Provider != c.Provider {
		if users := r.usersOf(c.Key); len(users) > 0 {
			return fmt.Errorf("凭据正被 %s 使用，不能更换服务商；请先让它们改用其他凭据", userNames(users))
		}
	}
	return nil
}

// userNames 把引用方列成「DDNS "名称"、SSL "名称"」，模块名用界面通用的英文缩写，各语言都能直接显示。
func userNames(users []User) string {
	names := make([]string, 0, len(users))
	for _, u := range users {
		name := u.Name
		if name == "" {
			name = u.Key
		}
		names = append(names, fmt.Sprintf("%s %q", strings.ToUpper(u.Module), name))
	}
	return strings.Join(names, ", ")
}

func (r *Registry) view(c *Credential) any {
	v := View{Credential: *c, Users: r.usersOf(c.Key)}
	v.Credentials.Secret = crud.Mask(c.Credentials.Secret)
	return v
}

// Routes 注册凭据的增删改查接口（/credentials）与服务商列表（/providers），路径相对于应用挂载的 /api/dnscreds。
func (r *Registry) Routes(mux module.Router) {
	col := &crud.Collection[Credential]{
		Mu:       &r.mu,
		Items:    &r.cfg.Credentials,
		Save:     r.saveLocked,
		Key:      func(c *Credential) *string { return &c.Key },
		Enabled:  func(c *Credential) *bool { return &c.Enable },
		Validate: func(c *Credential) error { return c.Validate() },
		Check:    r.checkLocked,
		Merge: func(old, updated *Credential) {
			crud.KeepSecret(old.Credentials.Secret, &updated.Credentials.Secret)
		},
		Copy: func(src, dst *Credential) {
			crud.KeepSecret(src.Credentials.Secret, &dst.Credentials.Secret)
		},
		View: r.view,
		// 查看被脱敏的凭据密钥明文
		Secrets: func(c *Credential) map[string]string {
			return map[string]string{"secret": c.Credentials.Secret}
		},
		BeforeRemove: func(c *Credential) error {
			if users := r.usersOf(c.Key); len(users) > 0 {
				return fmt.Errorf("凭据正被 %s 使用，请先让它们改用其他凭据", userNames(users))
			}
			return nil
		},
		Changed: r.notify,
		Max:     maxItems,
	}
	col.Register(mux, "/credentials")
	mux.HandleFunc("GET /providers", func(w http.ResponseWriter, _ *http.Request) {
		httpx.OK(w, dnsprovider.List())
	})
	module.DocOf(mux, "GET /providers", module.Doc{Summary: "DNS 服务商列表", Resp: []dnsprovider.Meta{}})
}
