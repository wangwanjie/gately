package logbuf

import (
	"context"
	"math/rand/v2"
	"strconv"
)

// 关联 ID（rid）：同一个 Web 请求在访问日志、WAF 命中与入侵防护记录里使用同一个值，
// 日志页按它把一次请求经过的各模块记录串起来。由服务端生成，访客无法指定。

type ctxKeyRID struct{}

// NewRID 生成一个关联 ID：16 位十六进制。只用于关联日志，不作为安全凭据，用快速的伪随机数即可
func NewRID() string {
	s := strconv.FormatUint(rand.Uint64(), 16)
	for len(s) < 16 {
		s = "0" + s
	}
	return s
}

// WithRID 把关联 ID 放进上下文
func WithRID(ctx context.Context, rid string) context.Context {
	return context.WithValue(ctx, ctxKeyRID{}, rid)
}

// RIDFrom 取出上下文中的关联 ID，没有时为空串
func RIDFrom(ctx context.Context) string {
	s, _ := ctx.Value(ctxKeyRID{}).(string)
	return s
}
