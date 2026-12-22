package docker

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// LogLine 是容器日志的一行：stream 为 stdout 或 stderr（TTY 容器不区分，为空），time 为 Docker 记录的时间戳（RFC 3339），
// text 为原样的文本（可能含 ANSI 控制序列，由前端按文本安全显示）；service 为 Compose 服务（或容器）名称
type LogLine struct {
	Stream  string `json:"stream,omitempty"`
	Time    string `json:"time,omitempty"`
	Text    string `json:"text"`
	Service string `json:"service,omitempty"`
}

// LogLines 返回容器最近 tail 行日志，按行拆开并保留输出流（标准输出、标准错误）与时间戳。
func (c *Client) LogLines(ctx context.Context, id string, tail int) ([]LogLine, error) {
	q := url.Values{"stdout": {"1"}, "stderr": {"1"}, "tail": {fmt.Sprint(tail)}, "timestamps": {"1"}}
	base, err := c.endpoint(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/containers/"+url.PathEscape(id)+"/logs?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, &APIError{Status: resp.StatusCode, Message: string(b)}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	return splitLogLines(data), nil
}

// splitLogLines 把 Docker 日志流拆成行：多路复用流按帧区分标准输出（1）与标准错误（2），同一输出流跨帧的半行会拼回整行；
// 不是多路复用格式（TTY 容器）时按纯文本拆行，输出流为空。每行开头的时间戳（timestamps=1 时）拆到 Time 字段。
func splitLogLines(data []byte) []LogLine {
	var out []LogLine
	emit := func(stream, line string) {
		line = strings.TrimSuffix(line, "\r")
		ts := ""
		if i := strings.IndexByte(line, ' '); i > 0 {
			if _, err := time.Parse(time.RFC3339Nano, line[:i]); err == nil {
				ts, line = line[:i], line[i+1:]
			}
		}
		out = append(out, LogLine{Stream: stream, Time: ts, Text: line})
	}
	if !multiplexed(data) {
		for _, l := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
			if l != "" {
				emit("", l)
			}
		}
		return out
	}
	partial := map[string]string{}
	rest := data
	for len(rest) >= 8 {
		stream := "stdout"
		if rest[0] == 2 {
			stream = "stderr"
		}
		n := int(binary.BigEndian.Uint32(rest[4:8]))
		if 8+n > len(rest) {
			n = len(rest) - 8
		}
		chunk := partial[stream] + string(rest[8:8+n])
		rest = rest[8+n:]
		lines := strings.Split(chunk, "\n")
		for _, l := range lines[:len(lines)-1] {
			emit(stream, l)
		}
		partial[stream] = lines[len(lines)-1]
	}
	for _, s := range []string{"stdout", "stderr"} {
		if partial[s] != "" {
			emit(s, partial[s])
		}
	}
	// 两个输出流分帧交错，按时间戳排序（相同或没有时间戳时保持原顺序）
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Time != "" && out[j].Time != "" && out[i].Time < out[j].Time
	})
	return out
}

// multiplexed 判断是否为 Docker 多路复用日志流（每帧 8 字节头：流类型 0/1/2、三个 0、长度）
func multiplexed(data []byte) bool {
	return len(data) >= 8 && (data[0] == 0 || data[0] == 1 || data[0] == 2) && data[1] == 0 && data[2] == 0 && data[3] == 0
}

// ContainerState 是容器的运行状态，日志页据此在容器已退出时说明「退出前的最后 N 行」
type ContainerState struct {
	Status     string `json:"status"`
	Running    bool   `json:"running"`
	ExitCode   int    `json:"exitCode"`
	OOMKilled  bool   `json:"oomKilled"`
	Error      string `json:"error,omitempty"`
	StartedAt  string `json:"startedAt,omitempty"`
	FinishedAt string `json:"finishedAt,omitempty"`
	// RestartCount 为 Docker 记录的自动重启次数
	RestartCount int `json:"restartCount"`
}

// State 读取容器的运行状态
func (c *Client) State(ctx context.Context, id string) (*ContainerState, error) {
	raw, err := c.Inspect(ctx, id)
	if err != nil {
		return nil, err
	}
	var st struct {
		Status     string
		Running    bool
		ExitCode   int
		OOMKilled  bool
		Error      string
		StartedAt  string
		FinishedAt string
	}
	if s, ok := raw["State"]; ok {
		_ = json.Unmarshal(s, &st)
	}
	out := &ContainerState{Status: st.Status, Running: st.Running, ExitCode: st.ExitCode, OOMKilled: st.OOMKilled, Error: st.Error}
	// Docker 用 0001-01-01 表示没有发生过
	if !strings.HasPrefix(st.StartedAt, "0001-") {
		out.StartedAt = st.StartedAt
	}
	if !strings.HasPrefix(st.FinishedAt, "0001-") {
		out.FinishedAt = st.FinishedAt
	}
	if rc, ok := raw["RestartCount"]; ok {
		_ = json.Unmarshal(rc, &out.RestartCount)
	}
	return out, nil
}
