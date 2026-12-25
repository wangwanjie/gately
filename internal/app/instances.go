package app

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/httpx"
)

// instancesName 是实例收藏的配置名（instances.json）。
const instancesName = "instances"

// 实例收藏的数量与长度上限。
const (
	maxInstances     = 100
	maxInstanceAlias = 64
	maxInstanceNote  = 200
	maxInstanceURL   = 2048
	maxInstanceGroup = 32
)

// Instance 是收藏的一个 Gately 实例：打开时在浏览器新标签页中访问对方的管理界面，由对方自行要求登录。
// 默认只保存地址与别名；绑定只读令牌后可以汇总对方的状态（见 instances_status.go）。
type Instance struct {
	Key string `json:"key"`
	// Alias 为别名，区分多台同名主机（例如两台都叫 gately 的路由器）
	Alias string `json:"alias"`
	// URL 为对方管理界面地址（http 或 https，可带安全入口路径），不能包含用户名与密码
	URL   string `json:"url"`
	Group string `json:"group,omitempty"`
	Note  string `json:"note,omitempty"`
	// Binding 为读取状态的凭据，只写入配置文件；接口返回前清空，保存列表时忽略请求中的值
	Binding *InstanceBinding `json:"binding,omitempty"`
	// Bound 表示已绑定，只用于接口返回，不写入配置文件
	Bound bool `json:"bound,omitempty"`
}

type instancesFile struct {
	Instances []Instance `json:"instances"`
}

// find 按 key 查找条目，不存在时返回 nil。
func (f *instancesFile) find(key string) *Instance {
	for i := range f.Instances {
		if f.Instances[i].Key == key {
			return &f.Instances[i]
		}
	}
	return nil
}

// view 返回去掉凭据、可以返回给界面的副本。
func (f instancesFile) view() instancesFile {
	out := instancesFile{Instances: make([]Instance, len(f.Instances))}
	for i, it := range f.Instances {
		it.Bound = it.Binding != nil
		it.Binding = nil
		out.Instances[i] = it
	}
	return out
}

// instancesMu 串行化实例收藏的读改写。
var instancesMu sync.Mutex

// Validate 校验并规范化一条收藏（保存与演示数据校验共用）。
func (it *Instance) Validate() error {
	it.Alias = strings.TrimSpace(it.Alias)
	it.URL = strings.TrimSpace(it.URL)
	it.Group = strings.TrimSpace(it.Group)
	it.Note = strings.TrimSpace(it.Note)
	if it.Alias == "" {
		return fmt.Errorf("别名不能为空")
	}
	if utf8.RuneCountInString(it.Alias) > maxInstanceAlias {
		return fmt.Errorf("别名不能超过 %d 个字符", maxInstanceAlias)
	}
	if utf8.RuneCountInString(it.Group) > maxInstanceGroup {
		return fmt.Errorf("分组名称不能超过 %d 个字符", maxInstanceGroup)
	}
	if utf8.RuneCountInString(it.Note) > maxInstanceNote {
		return fmt.Errorf("备注不能超过 %d 个字符", maxInstanceNote)
	}
	if len(it.URL) > maxInstanceURL {
		return fmt.Errorf("地址过长")
	}
	u, err := url.Parse(it.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("实例地址必须是 http:// 或 https:// 开头的完整地址")
	}
	if u.User != nil {
		// 地址里的用户名与密码会以明文保存在配置中并出现在浏览器历史里
		return fmt.Errorf("实例地址不能包含用户名或密码，请在打开后登录")
	}
	// 只保留协议、主机、路径与锚点；查询串常带令牌，不予保存
	if u.RawQuery != "" || u.ForceQuery {
		return fmt.Errorf("实例地址不能包含查询参数（?…），以免保存令牌")
	}
	it.URL = u.String()
	return nil
}

func (a *App) loadInstances() (instancesFile, error) {
	var f instancesFile
	if _, err := a.store.Load(instancesName, &f); err != nil {
		return f, err
	}
	if f.Instances == nil {
		f.Instances = []Instance{}
	}
	return f, nil
}

// handleInstancesGet 返回实例收藏列表。只读账号也可查看（只有地址与别名）。
func (a *App) handleInstancesGet(w http.ResponseWriter, r *http.Request) {
	instancesMu.Lock()
	defer instancesMu.Unlock()
	f, err := a.loadInstances()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	f = f.view()
	if !auth.Allowed(r.Context(), "instances:write") {
		// 地址路径可能是对方实例的安全入口，只读身份只看协议与主机端口
		for i := range f.Instances {
			f.Instances[i].URL = instanceOrigin(f.Instances[i].URL)
		}
	}
	httpx.OK(w, f)
}

// instanceOrigin 去掉地址中的路径，路径非空时以掩码占位，表示存在被隐藏的安全入口。
func instanceOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return crud.SecretMask
	}
	if u.Path != "" && u.Path != "/" {
		return u.Scheme + "://" + u.Host + "/" + crud.SecretMask
	}
	return u.Scheme + "://" + u.Host + "/"
}

// handleInstancesPut 以整个列表替换实例收藏（新增、修改、删除、排序都通过它完成）。
func (a *App) handleInstancesPut(w http.ResponseWriter, r *http.Request) {
	var req instancesFile
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if len(req.Instances) > maxInstances {
		httpx.Error(w, http.StatusBadRequest, "实例收藏最多 %d 个", maxInstances)
		return
	}
	seenURL := map[string]bool{}
	for i := range req.Instances {
		it := &req.Instances[i]
		if err := it.Validate(); err != nil {
			httpx.Error(w, http.StatusBadRequest, "第 %d 个实例：%v", i+1, err)
			return
		}
		key := strings.ToLower(strings.TrimRight(it.URL, "/"))
		if seenURL[key] {
			httpx.Error(w, http.StatusBadRequest, "实例地址重复：%s", it.URL)
			return
		}
		seenURL[key] = true
	}
	// 新条目分配随机 key（不用序号），删除后再新增的条目不会沿用旧条目的标识，时间线里也就不会混在一起
	seenKey := map[string]bool{}
	for i := range req.Instances {
		k := &req.Instances[i].Key
		if *k == "" || seenKey[*k] || len(*k) > 32 {
			*k = crud.NewKey()
		}
		seenKey[*k] = true
	}
	if req.Instances == nil {
		req.Instances = []Instance{}
	}
	instancesMu.Lock()
	defer instancesMu.Unlock()
	old, err := a.loadInstances()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	for i := range req.Instances {
		it := &req.Instances[i]
		it.Binding, it.Bound = nil, false
		// 绑定只经专用接口修改。协议、主机或端口变了就解除绑定，令牌不会被发往新地址
		if o := old.find(it.Key); o != nil && instanceBase(o.URL) == instanceBase(it.URL) {
			it.Binding = o.Binding
		}
	}
	if err := a.store.Save(instancesName, req); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	httpx.OK(w, req.view())
}
