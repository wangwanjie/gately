package logbuf

import (
	"context"
	"errors"
	"time"
)

// AroundResult 是一条日志的前后文：Entries 按时间顺序，包含目标本身（找到时）。
type AroundResult struct {
	Entries []Entry `json:"entries"`
	// Found 为 false 表示目标日志已被清空、轮转或过期，Entries 只是附近（序号相邻）的记录
	Found bool `json:"found"`
	// HasBefore、HasAfter 表示更早、更晚还有符合条件的日志，可以继续翻页
	HasBefore bool `json:"hasBefore"`
	HasAfter  bool `json:"hasAfter"`
}

// aroundTimeSlack 为向后查找时按时间跳过旧文件的余量：系统时钟偶尔回拨，序号更大的日志时间可能略早
const aroundTimeSlack = time.Minute

// errAroundEnough 让导出提前结束：向后的日志已经凑够
var errAroundEnough = errors.New("enough")

// Around 返回序号 seq 的日志及其前 before 条、后 after 条满足 f 的日志（f 为 nil 表示不过滤）。
// 目标本身不受 f 约束（用户正在看它），前后文按 f 过滤；更早的部分与查询一样会继续查找日志文件，
// 更晚的部分从目标时间附近的文件开始顺序读取，读够即停止。
func (b *Buffer) Around(ctx context.Context, seq uint64, before, after int, f *Filter) AroundResult {
	var res AroundResult
	if seq == 0 {
		return res
	}
	// 目标本身
	var target *Entry
	if t := b.QueryContext(ctx, seq-1, seq+1, 1, nil); len(t) == 1 && t[0].Seq == seq {
		target = &t[0]
		res.Found = true
	}
	// 更早：多取一条判断是否还有更早的
	var older []Entry
	if before > 0 {
		older = b.QueryContext(ctx, 0, seq, before+1, f)
		if len(older) > before {
			res.HasBefore = true
			older = older[len(older)-before:]
		}
	}
	// 更晚：按时间从目标附近开始顺序读取，取 after+1 条
	var newer []Entry
	if after > 0 {
		nf := Filter{}
		if f != nil {
			nf = *f
		}
		if nf.After < seq {
			nf.After = seq
		}
		if target != nil {
			from := target.Time.Add(-aroundTimeSlack)
			if nf.From.IsZero() || from.After(nf.From) {
				nf.From = from
			}
		} else if len(older) > 0 {
			from := older[len(older)-1].Time.Add(-aroundTimeSlack)
			if nf.From.IsZero() || from.After(nf.From) {
				nf.From = from
			}
		}
		err := b.Export(ctx, &nf, func(e *Entry) error {
			newer = append(newer, *e)
			if len(newer) > after {
				return errAroundEnough
			}
			return nil
		})
		_ = err
		if len(newer) > after {
			res.HasAfter = true
			newer = newer[:after]
		}
	}
	res.Entries = make([]Entry, 0, len(older)+1+len(newer))
	res.Entries = append(res.Entries, older...)
	if target != nil {
		res.Entries = append(res.Entries, *target)
	}
	res.Entries = append(res.Entries, newer...)
	return res
}
