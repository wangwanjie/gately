package logbuf

import (
	"os"
	"time"
)

// StorageFile 是一个日志文件（当前文件、历史文件或归档）
type StorageFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	// Start 为文件中第一条日志的时间（归档取自文件名），未知时为零值
	Start time.Time `json:"start,omitzero"`
	// Kind 为 current 当前文件、history 历史文件（.1）、archive 归档
	Kind string `json:"kind"`
}

// StorageInfo 是一个日志缓冲的实际存储状态：内存与落盘、文件与大小、最早与最新的记录、清理策略与写盘失败情况
type StorageInfo struct {
	// Persisting 为是否开启了落盘；关闭时日志只在内存里，重启后丢失
	Persisting bool   `json:"persisting"`
	Path       string `json:"path,omitempty"`
	// Archive 为按天归档（访问日志），KeepDays、KeepBytes 为归档的保留天数与总大小上限；FileBytes 为单个文件的上限
	Archive   bool          `json:"archive"`
	KeepDays  int           `json:"keepDays,omitempty"`
	KeepBytes int64         `json:"keepBytes,omitempty"`
	FileBytes int64         `json:"fileBytes,omitempty"`
	Files     []StorageFile `json:"files"`
	// TotalBytes 为全部日志文件的大小合计
	TotalBytes int64 `json:"totalBytes"`
	// MemCount、MemCap 为内存缓冲中的条数与容量
	MemCount int `json:"memCount"`
	MemCap   int `json:"memCap"`
	// MinLevel 为当前生效的最低记录级别（低于它的日志不记录）
	MinLevel string `json:"minLevel"`
	// Oldest、Newest 为保留的最早、最新一条日志的时间（含文件），没有日志时为零值
	Oldest time.Time `json:"oldest,omitzero"`
	Newest time.Time `json:"newest,omitzero"`
	// WriteError 为最近一次写盘失败的原因（之后没有成功写盘时才给出），WriteErrorAt 为时间，WriteFails 为累计失败次数
	WriteError   string    `json:"writeError,omitempty"`
	WriteErrorAt time.Time `json:"writeErrorAt,omitzero"`
	WriteFails   int       `json:"writeFails,omitempty"`
	LastWrite    time.Time `json:"lastWrite,omitzero"`
}

// levelName 把级别顺序换回名称
func levelName(n int32) string {
	switch n {
	case lvDebug:
		return LevelDebug
	case lvInfo:
		return LevelInfo
	case lvWarn:
		return LevelWarn
	case lvError:
		return LevelError
	}
	return LevelDebug
}

// StorageInfo 返回实际的存储状态。读取文件大小与第一行的时间，开销与文件数量成正比，按需调用（不要放进轮询）。
func (b *Buffer) StorageInfo() StorageInfo {
	b.mu.Lock()
	info := StorageInfo{MemCount: b.count, MemCap: b.size, MinLevel: levelName(b.minLevel.Load())}
	if b.count > 0 {
		info.Oldest = b.at(0).Time
		info.Newest = b.at(b.count - 1).Time
	}
	sink := b.sink
	b.mu.Unlock()
	if sink == nil {
		info.Files = []StorageFile{}
		return info
	}
	sink.mu.Lock()
	opt := sink.opt
	info.WriteFails = sink.writeFails
	info.LastWrite = sink.writeOK
	if sink.writeErr != "" && sink.writeErrAt.After(sink.writeOK) {
		info.WriteError, info.WriteErrorAt = sink.writeErr, sink.writeErrAt
	}
	sink.mu.Unlock()
	info.Persisting = true
	info.Path = sink.path
	info.Archive = opt.Archive
	info.KeepDays = opt.KeepDays
	info.KeepBytes = opt.KeepBytes
	info.FileBytes = opt.FileBytes
	add := func(path, kind string, start time.Time) {
		st, err := os.Lstat(path)
		if err != nil || !st.Mode().IsRegular() {
			return
		}
		if start.IsZero() && kind != "archive" {
			start = firstEntryTime(path)
		}
		info.Files = append(info.Files, StorageFile{Name: path, Size: st.Size(), Start: start, Kind: kind})
		info.TotalBytes += st.Size()
		if !start.IsZero() && (info.Oldest.IsZero() || start.Before(info.Oldest)) {
			info.Oldest = start
		}
	}
	add(sink.path, "current", time.Time{})
	add(sink.path+".1", "history", time.Time{})
	if opt.Archive {
		for _, a := range sink.listArchives() {
			for _, p := range a.paths() {
				add(p, "archive", a.start)
			}
		}
	}
	if info.Files == nil {
		info.Files = []StorageFile{}
	}
	return info
}
