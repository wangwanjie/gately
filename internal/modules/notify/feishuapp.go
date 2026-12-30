package notify

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/webhook"
)

const (
	// feishuBase 为飞书开放平台地址；国际版 Lark 在渠道的 URL 中填 https://open.larksuite.com
	feishuBase = "https://open.feishu.cn"
	// maxFeishuReceivers 为一个渠道最多的接收者数量：逐个调用发送接口，数量过多会超过单次投递的时限
	maxFeishuReceivers = 20
	// maxFeishuText 为正文最多的字符数，富文本消息的请求体上限为 30 KB
	maxFeishuText = 4000
)

// splitFeishuReceivers 拆分接收者：逗号（含中文逗号）、分号与空白都可分隔，去掉空项与重复项。ID 区分大小写，保持原样。
func splitFeishuReceivers(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return strings.ContainsRune(",，;； \t\r\n", r)
	})
	seen := map[string]bool{}
	out := parts[:0]
	for _, p := range parts {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// feishuReceiveType 按接收者的格式判断 ID 类型：群 oc_、用户 open_id ou_、union_id on_、邮箱，其余按 user_id。
func feishuReceiveType(id string) string {
	switch {
	case strings.Contains(id, "@"):
		return "email"
	case strings.HasPrefix(id, "oc_"):
		return "chat_id"
	case strings.HasPrefix(id, "ou_"):
		return "open_id"
	case strings.HasPrefix(id, "on_"):
		return "union_id"
	}
	return "user_id"
}

// feishuAPIError 是飞书接口返回的业务错误。
type feishuAPIError struct {
	code int
	msg  string
}

func (e *feishuAPIError) Error() string {
	return fmt.Sprintf("飞书接口返回错误 %d: %s", e.code, e.msg)
}

// feishuPost 调用飞书开放平台接口并检查业务码。飞书出错时多为 HTTP 400 且响应体带 code 与 msg，优先展示这两项；
// 响应不是预期的 JSON 时（如地址填成了普通网页）按失败处理。
func feishuPost(ctx context.Context, target, token string, body, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := clientFrom(ctx).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return err
	}
	var st struct {
		Code *int   `json:"code"`
		Msg  string `json:"msg"`
	}
	if json.Unmarshal(raw, &st) != nil || st.Code == nil {
		return &webhook.ResponseError{Summary: fmt.Sprintf("HTTP %d", resp.StatusCode), Body: shorten(string(raw))}
	}
	if *st.Code != 0 {
		return &feishuAPIError{code: *st.Code, msg: shorten(st.Msg)}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &webhook.ResponseError{Summary: fmt.Sprintf("HTTP %d", resp.StatusCode), Body: shorten(string(raw))}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// feishuContent 生成富文本（post）消息内容：每行一个段落，只用 text 标签，
// 事件中的访客文本（如请求路径里的 <at user_id="all">）按原文显示，不会被解析成 @ 或链接。
func feishuContent(msg Message) (string, error) {
	type node struct {
		Tag  string `json:"tag"`
		Text string `json:"text"`
	}
	var rows [][]node
	for _, line := range strings.Split(truncate(msg.Text, maxFeishuText), "\n") {
		rows = append(rows, []node{{Tag: "text", Text: line}})
	}
	b, err := json.Marshal(map[string]any{
		"zh_cn": map[string]any{"title": truncate(msg.Title, 255), "content": rows},
	})
	return string(b), err
}

// feishuUUID 为同一事件发给同一接收者的去重标识：飞书在 1 小时内对相同 uuid 至多成功发送一条，
// 请求已送达但响应丢失后重试时，接收者不会重复收到。
func feishuUUID(ch Channel, msg Message, receiver string) string {
	e := msg.Event
	sum := sha256.Sum256([]byte(strings.Join([]string{
		ch.Key, ch.User, receiver, e.Type, e.Source, e.Title, e.Message, e.Time.UTC().Format(time.RFC3339Nano),
	}, "\x00")))
	return hex.EncodeToString(sum[:16])
}

// sendFeishuApp 以飞书企业自建应用机器人的身份发消息：User 为 App ID，Secret 为 App Secret，Target 为接收者。
// 先换取 tenant_access_token，再逐个接收者发送；某个接收者失败不影响其余接收者，最后汇总错误，
// 之后的重试与补推只发给失败的接收者（msg.Receivers），已收到的不会重复收到。
// 令牌不缓存：有效期内重复获取返回的是同一个令牌，缓存反而要处理应用密钥重置后的失效。
func sendFeishuApp(ctx context.Context, ch Channel, msg Message) error {
	base := strings.TrimRight(ch.URL, "/")
	if base == "" {
		base = feishuBase
	}
	var auth struct {
		Token string `json:"tenant_access_token"`
	}
	err := feishuPost(ctx, base+"/open-apis/auth/v3/tenant_access_token/internal", "",
		map[string]string{"app_id": ch.User, "app_secret": ch.Secret}, &auth)
	if err != nil {
		return err
	}
	if auth.Token == "" {
		return errors.New("飞书接口没有返回访问凭证")
	}
	content, err := feishuContent(msg)
	if err != nil {
		return err
	}
	var fails, summaries []string
	re := &receiverError{rejected: true}
	for _, id := range splitFeishuReceivers(ch.Target) {
		// 等待补推期间从渠道中删除的接收者不再发送
		if len(msg.Receivers) > 0 && !slices.Contains(msg.Receivers, id) {
			continue
		}
		target := base + "/open-apis/im/v1/messages?receive_id_type=" + url.QueryEscape(feishuReceiveType(id))
		err := feishuPost(ctx, target, auth.Token, map[string]string{
			"receive_id": id, "msg_type": "post", "content": content, "uuid": feishuUUID(ch, msg, id),
		}, nil)
		if err != nil {
			fails = append(fails, id+": "+err.Error())
			summaries = append(summaries, id+": "+webhook.Summary(err))
			re.failed = append(re.failed, id)
			var ae *feishuAPIError
			if !errors.As(err, &ae) {
				re.rejected = false
			}
		}
	}
	if len(fails) > 0 {
		re.text, re.summary = strings.Join(fails, "; "), strings.Join(summaries, "; ")
		return re
	}
	return nil
}
