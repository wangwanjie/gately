package tailscale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

// ensureService 创建缺少的 Service 定义；已存在时只在端口或标签不一致时更新，备注、地址、注解等其他内容原样保留。
// 定义中的端口要求发布它的节点全部配置，因此与 Gately 中的端口保持一致；标签只补充，不移除后台已有的。
func (a *serviceAPI) ensureService(ctx context.Context, s *Service) error {
	path := "/api/v2/tailnet/" + url.PathEscape(a.tailnet) + "/services/" + url.PathEscape(s.svc())
	status, body, err := a.do(ctx, http.MethodGet, path, "", "")
	if err != nil {
		return err
	}
	// 用原始字段保存，更新时不会丢掉这里不认识的内容
	def := map[string]json.RawMessage{}
	var ports, tags []string
	switch status {
	case http.StatusOK:
		if err := json.Unmarshal(body, &def); err != nil {
			return fmt.Errorf("无法解析 Service 定义: %w", err)
		}
		for key, dst := range map[string]*[]string{"ports": &ports, "tags": &tags} {
			if v, ok := def[key]; ok {
				if err := json.Unmarshal(v, dst); err != nil {
					return fmt.Errorf("无法解析 Service 定义: %w", err)
				}
			}
		}
	case http.StatusNotFound:
		def["name"] = mustJSON(s.svc())
		if s.Remark != "" {
			def["comment"] = mustJSON(s.Remark)
		}
	default:
		return apiError(status, body)
	}
	wantPorts, wantTags := servicePorts(s, ports), slices.Clone(tags)
	for _, tag := range s.Tags {
		if !slices.Contains(wantTags, tag) {
			wantTags = append(wantTags, tag)
		}
	}
	if status == http.StatusOK && slices.Equal(wantPorts, ports) && slices.Equal(wantTags, tags) {
		return nil
	}
	def["ports"] = mustJSON(wantPorts)
	if len(wantTags) > 0 {
		def["tags"] = mustJSON(wantTags)
	}
	// id 为只读字段
	delete(def, "id")
	status, body, err = a.do(ctx, http.MethodPut, path, "application/json", string(mustJSON(def)))
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return apiError(status, body)
	}
	return nil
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

// syncDefinitions 同步启用的 Service 的定义，返回整体失败的原因与各个 Service 失败的原因（key 为名称）。
// 失败只影响定义，不影响本机的发布与撤销。stale 返回 true 时提前结束。
func syncDefinitions(ctx context.Context, client *http.Client, tailnet string, creds apiCredentials, services []Service, stale func() bool) (string, map[string]string) {
	if tailnet == "" {
		return "无法确定当前的 tailnet", nil
	}
	api, err := newServiceAPI(ctx, client, tailnet, creds.id, creds.secret)
	if err != nil {
		return err.Error(), nil
	}
	errs := map[string]string{}
	for i := range services {
		if !services[i].Enable {
			continue
		}
		if stale() {
			break
		}
		if err := api.ensureService(ctx, &services[i]); errors.Is(err, errServiceAPIUnreachable) {
			return err.Error(), errs
		} else if err != nil {
			errs[services[i].Name] = err.Error()
		}
	}
	return "", errs
}
