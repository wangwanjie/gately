package tailscale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// serviceAPIBase 为 Tailscale 管理接口的地址，测试中替换
var serviceAPIBase = "https://api.tailscale.com"

// serviceAPITimeout 是单个管理接口请求的最长时间：同步定义期间 Serve 与 Service 的应用都在等待
const serviceAPITimeout = 10 * time.Second

// portsNotValidated 表示 Service 定义不校验端口，见于其他工具创建的定义
const portsNotValidated = "do-not-validate"

// errServiceAPIUnreachable 表示连不上管理接口，后面的 Service 不必再逐个等待超时
var errServiceAPIUnreachable = errors.New("无法连接 Tailscale API")

// serviceAPI 通过 Tailscale 管理接口维护 tailnet 中的 Service 定义。发布仍由本机的 tailscale serve 完成。
type serviceAPI struct {
	client  *http.Client
	tailnet string
	token   string
}

// apiCredentials 是 Tailscale OAuth 客户端凭据，未填写时为空。
type apiCredentials struct {
	id     string
	secret string
}

func (s *Options) apiCredentials() apiCredentials {
	return apiCredentials{id: s.APIClientID, secret: s.APIClientSecret}
}

// newServiceAPI 用 OAuth 客户端凭据换取短期令牌，只申请 services 权限。
func newServiceAPI(ctx context.Context, client *http.Client, tailnet, clientID, clientSecret string) (*serviceAPI, error) {
	// 请求带有凭据，不跟随重定向，避免发往其他主机
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	a := &serviceAPI{client: &c, tailnet: tailnet}
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {clientID}, "client_secret": {clientSecret}, "scope": {"services"}}
	status, body, err := a.do(ctx, http.MethodPost, "/api/v2/oauth/token", "application/x-www-form-urlencoded", form.Encode())
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("获取访问令牌失败，请检查 OAuth 凭据与 Services 写入权限: %w", apiError(status, body))
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if json.Unmarshal(body, &token) != nil || token.AccessToken == "" {
		return nil, errors.New("获取访问令牌失败：响应中没有令牌")
	}
	a.token = token.AccessToken
	return a, nil
}

// do 执行一次请求并读完响应。
func (a *serviceAPI) do(ctx context.Context, method, path, contentType, body string) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, serviceAPITimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, serviceAPIBase+path, strings.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", errServiceAPIUnreachable, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", errServiceAPIUnreachable, err)
	}
	return resp.StatusCode, data, nil
}

// apiError 把失败的响应整理为错误，附带接口返回的说明。
func apiError(status int, body []byte) error {
	var detail struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &detail)
	msg := strings.TrimSpace(detail.Message)
	if msg == "" {
		msg = http.StatusText(status)
	}
	if r := []rune(msg); len(r) > 300 {
		msg = string(r[:300])
	}
	return fmt.Errorf("HTTP %d: %s", status, msg)
}

// ownerAnnotation 是 Service 定义中记录归属的注解，值为 {"实例 key": ["该实例添加的标签"]}。
// 只有记录了本实例的定义才会被修改或删除；注解不参与访问控制，不需要在 tagOwners 中定义。
const ownerAnnotation = "gately.cn/owners"

// Service 定义的归属。
const (
	// definitionManaged 由本实例创建或接管，端口与标签随 Gately 更新，删除 Service 时一并删除
	definitionManaged = "managed"
	// definitionExternal 由管理后台、其他工具或其他实例创建，不改动，接管后才由本实例管理
	definitionExternal = "external"
)

// managedDefinition 是本地保存的、由本实例管理的定义。在 Tailscale 管理后台编辑定义会丢掉注解，
// 此时 ID 相同说明仍是同一个定义，据此恢复归属；后台删除重建的定义 ID 不同，按外部创建处理。
type managedDefinition struct {
	ID string `json:"id"`
	// Tags 为归本实例管理的标签
	Tags []string `json:"tags,omitempty"`
}

// serviceDef 是 tailnet 中的一个 Service 定义。
type serviceDef struct {
	// raw 保存原始字段，更新时不会丢掉这里不认识的内容
	raw map[string]json.RawMessage
	// id 为控制服务器分配的稳定标识
	id          string
	ports, tags []string
	annotations map[string]string
	// owners 为 ownerAnnotation 的内容，无法识别时为空，按外部创建处理
	owners map[string][]string
}

func (a *serviceAPI) servicePath(svc string) string {
	return "/api/v2/tailnet/" + url.PathEscape(a.tailnet) + "/services/" + url.PathEscape(svc)
}

// getService 读取定义，不存在时返回 nil。
func (a *serviceAPI) getService(ctx context.Context, svc string) (*serviceDef, error) {
	status, body, err := a.do(ctx, http.MethodGet, a.servicePath(svc), "", "")
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotFound {
		return nil, nil
	}
	if status != http.StatusOK {
		return nil, apiError(status, body)
	}
	d := &serviceDef{}
	if err := json.Unmarshal(body, &d.raw); err != nil {
		return nil, fmt.Errorf("无法解析 Service 定义: %w", err)
	}
	for key, dst := range map[string]any{"id": &d.id, "ports": &d.ports, "tags": &d.tags, "annotations": &d.annotations} {
		if v, ok := d.raw[key]; ok {
			if err := json.Unmarshal(v, dst); err != nil {
				return nil, fmt.Errorf("无法解析 Service 定义: %w", err)
			}
		}
	}
	if json.Unmarshal([]byte(d.annotations[ownerAnnotation]), &d.owners) != nil {
		d.owners = nil
	}
	return d, nil
}

// putService 写入定义：端口、标签与归属以外的字段原样保留。新建时从响应取得 id。
func (a *serviceAPI) putService(ctx context.Context, svc string, d *serviceDef) error {
	annotations := maps.Clone(d.annotations)
	if annotations == nil {
		annotations = map[string]string{}
	}
	annotations[ownerAnnotation] = string(mustJSON(d.owners))
	d.raw["annotations"] = mustJSON(annotations)
	d.raw["ports"] = mustJSON(d.ports)
	// 标签全部移除时要写入空列表，新建且没有标签时省略
	if _, ok := d.raw["tags"]; ok || len(d.tags) > 0 {
		d.raw["tags"] = mustJSON(append([]string{}, d.tags...))
	}
	// id 为只读字段
	delete(d.raw, "id")
	status, body, err := a.do(ctx, http.MethodPut, a.servicePath(svc), "application/json", string(mustJSON(d.raw)))
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return apiError(status, body)
	}
	if d.id == "" {
		var saved struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(body, &saved) == nil {
			d.id = saved.ID
		}
	}
	return nil
}

func (d *serviceDef) ownedBy(owner string) bool {
	_, ok := d.owners[owner]
	return ok
}

// restoreOwner 在归属注解整个丢失、而 id 与本地记录一致时恢复 owner 的归属，返回是否恢复。
// 注解还在但没有 owner 时说明已由其他实例管理，不恢复。
func (d *serviceDef) restoreOwner(owner string, rec managedDefinition) bool {
	if _, ok := d.annotations[ownerAnnotation]; ok || d.id == "" || d.id != rec.ID {
		return false
	}
	d.owners = map[string][]string{owner: rec.Tags}
	return true
}

// setTags 让 owner 管理的标签变为 want：在 Gately 中填写过的标签都归 owner 管理，包括定义里原本就有的，
// 去掉后移除，其他实例在用的除外；没有在 Gately 中填写过的标签保留。接管已有的定义时，
// 填写着的标签同样记入，否则之后再也去不掉。
func (d *serviceDef) setTags(owner string, want []string) {
	mine := d.owners[owner]
	others := map[string]bool{}
	for o, tags := range d.owners {
		if o != owner {
			for _, tag := range tags {
				others[tag] = true
			}
		}
	}
	tags := []string{}
	for _, tag := range d.tags {
		if !slices.Contains(mine, tag) || slices.Contains(want, tag) || others[tag] {
			tags = append(tags, tag)
		}
	}
	for _, tag := range want {
		if !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	if d.owners == nil {
		d.owners = map[string][]string{}
	}
	d.tags, d.owners[owner] = tags, append([]string{}, want...)
}

// definitionInfo 是同步一个 Service 定义后的情况。
type definitionInfo struct {
	// state 为定义的归属
	state string
	// mismatch 表示未改动的外部定义与 Gately 中的端口不同
	mismatch bool
	// externalTags 为定义中有、但没有在 Gately 中填写的标签：在后台或由其他实例添加，不会移除
	externalTags []string
	// record 为由本实例管理的定义，用于保存到本地；外部创建的为空
	record managedDefinition
}

// info 整理定义的情况，s 为 Gately 中的配置。
func (d *serviceDef) info(s *Service, state string, mismatch bool) definitionInfo {
	return definitionInfo{state: state, mismatch: mismatch, externalTags: slices.DeleteFunc(slices.Clone(d.tags), func(tag string) bool { return slices.Contains(s.Tags, tag) })}
}

// ensureService 创建缺少的 Service 定义；由 owner 管理的定义在端口或标签不一致时更新，备注、地址等其他内容原样保留。
// 不由 owner 管理的定义不改动，claim 为 true 时先接管；rec 为本地保存的记录，注解丢失时据此恢复归属。
// 定义中的端口要求发布它的节点全部配置，因此与 Gately 中的端口保持一致。
func (a *serviceAPI) ensureService(ctx context.Context, s *Service, owner string, claim bool, rec managedDefinition) (definitionInfo, error) {
	d, err := a.getService(ctx, s.svc())
	if err != nil {
		return definitionInfo{}, err
	}
	created := d == nil
	if created {
		d = &serviceDef{raw: map[string]json.RawMessage{"name": mustJSON(s.svc())}}
		if s.Remark != "" {
			d.raw["comment"] = mustJSON(s.Remark)
		}
	}
	ports := servicePorts(s, d.ports)
	owned := d.ownedBy(owner)
	// 恢复归属后 owned 仍为 false，下面会重新写入注解
	if !created && !owned && !d.restoreOwner(owner, rec) && !claim {
		return d.info(s, definitionExternal, !slices.Equal(ports, d.ports)), nil
	}
	oldPorts, oldTags, oldRecord := d.ports, d.tags, d.owners[owner]
	d.ports = ports
	d.setTags(owner, s.Tags)
	if !owned || !slices.Equal(d.ports, oldPorts) || !slices.Equal(d.tags, oldTags) || !slices.Equal(d.owners[owner], oldRecord) {
		if err := a.putService(ctx, s.svc(), d); err != nil {
			return definitionInfo{}, err
		}
	}
	info := d.info(s, definitionManaged, false)
	info.record = managedDefinition{ID: d.id, Tags: d.owners[owner]}
	return info, nil
}

// deleteService 删除由 owner 管理的定义；还有其他实例在用时只去掉 owner 的记录与标签。
// 定义已不存在视为成功；不由 owner 管理的不改动，kept 为 true。
func (a *serviceAPI) deleteService(ctx context.Context, svc, owner string, rec managedDefinition) (kept bool, err error) {
	d, err := a.getService(ctx, svc)
	if err != nil || d == nil {
		return false, err
	}
	if !d.ownedBy(owner) && !d.restoreOwner(owner, rec) {
		return true, nil
	}
	if len(d.owners) > 1 {
		d.setTags(owner, nil)
		delete(d.owners, owner)
		return true, a.putService(ctx, svc, d)
	}
	status, body, err := a.do(ctx, http.MethodDelete, a.servicePath(svc), "", "")
	if err != nil {
		return false, err
	}
	if status != http.StatusOK && status != http.StatusNoContent && status != http.StatusNotFound {
		return false, apiError(status, body)
	}
	return false, nil
}

// listTags 返回 tailnet 中各个 Service 已使用的标签，只用于界面的输入建议，失败时为空。
func (a *serviceAPI) listTags(ctx context.Context) []string {
	status, body, err := a.do(ctx, http.MethodGet, "/api/v2/tailnet/"+url.PathEscape(a.tailnet)+"/services", "", "")
	if err != nil || status != http.StatusOK {
		return nil
	}
	var list struct {
		Services []struct {
			Tags []string `json:"tags"`
		} `json:"vipServices"`
	}
	if json.Unmarshal(body, &list) != nil {
		return nil
	}
	var out []string
	for _, s := range list.Services {
		out = append(out, s.Tags...)
	}
	return out
}

// servicePorts 返回定义应有的端口。cur 与期望一致（不计顺序）或设为不校验端口时原样返回，避免无意义的更新。
func servicePorts(s *Service, cur []string) []string {
	if slices.Contains(cur, portsNotValidated) {
		return cur
	}
	want := make([]string, 0, len(s.Endpoints))
	for _, e := range s.Endpoints {
		want = append(want, fmt.Sprintf("tcp:%d", e.Port))
	}
	slices.Sort(want)
	sorted := slices.Clone(cur)
	slices.Sort(sorted)
	if slices.Equal(sorted, want) {
		return cur
	}
	return want
}

// mustJSON 编码由字符串组成的值，不会失败。
func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// definitionSync 是一次同步定义的输入。
type definitionSync struct {
	creds apiCredentials
	// owner 为实例 key，写入归属注解
	owner    string
	services []Service
	// deletes 为待删除定义的 Service 名称，claim 判断是否接管已有的同名定义
	deletes []string
	claim   func(name string) bool
	// managed 为本地保存的记录，key 为 Service 名称；saved 在记录有变化时调用
	managed map[string]managedDefinition
	saved   func(name string, rec managedDefinition)
	// claimed 与 deleted 在接管、删除完成后调用；kept 表示定义仍保留在 tailnet 中
	claimed func(name string)
	deleted func(name string, kept bool)
	// stale 返回 true 时提前结束
	stale func() bool
}

// definitionResult 是同步定义的结果，各个 map 的 key 为 Service 名称。
type definitionResult struct {
	// err 为整体失败的原因，例如凭据无效
	err string
	// svcErr 与 delErr 为各个 Service 同步、删除定义失败的原因
	svcErr, delErr map[string]string
	// info 为已同步的定义的情况
	info map[string]definitionInfo
	// tags 为 tailnet 中已使用的标签
	tags []string
}

// syncDefinitions 删除待删除的定义，再同步启用的 Service 的定义。失败只影响定义，不影响本机的发布与撤销。
func syncDefinitions(ctx context.Context, client *http.Client, tailnet string, in definitionSync) definitionResult {
	res := definitionResult{svcErr: map[string]string{}, delErr: map[string]string{}, info: map[string]definitionInfo{}}
	if tailnet == "" {
		res.err = "无法确定当前的 tailnet"
		return res
	}
	api, err := newServiceAPI(ctx, client, tailnet, in.creds.id, in.creds.secret)
	if err != nil {
		res.err = err.Error()
		return res
	}
	for _, name := range in.deletes {
		if in.stale() {
			return res
		}
		kept, err := api.deleteService(ctx, "svc:"+name, in.owner, in.managed[name])
		if errors.Is(err, errServiceAPIUnreachable) {
			res.err = err.Error()
			return res
		}
		if err != nil {
			res.delErr[name] = err.Error()
			continue
		}
		in.deleted(name, kept)
	}
	for i := range in.services {
		s := &in.services[i]
		if !s.Enable {
			continue
		}
		if in.stale() {
			return res
		}
		claim := in.claim(s.Name)
		info, err := api.ensureService(ctx, s, in.owner, claim, in.managed[s.Name])
		if errors.Is(err, errServiceAPIUnreachable) {
			res.err = err.Error()
			return res
		}
		if err != nil {
			res.svcErr[s.Name] = err.Error()
			continue
		}
		res.info[s.Name] = info
		if old := in.managed[s.Name]; info.state == definitionManaged && (old.ID != info.record.ID || !slices.Equal(old.Tags, info.record.Tags)) {
			in.saved(s.Name, info.record)
		}
		if claim {
			in.claimed(s.Name)
		}
	}
	if !in.stale() {
		res.tags = api.listTags(ctx)
	}
	return res
}
