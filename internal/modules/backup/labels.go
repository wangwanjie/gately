package backup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

// labelsFile 记录本服务器写备份时用过的服务器标识，最近的在前。不用 .json 后缀：配置目录下的 *.json
// 都会打进备份，恢复到另一台服务器后会把原服务器的标识当成自己的，进而清理掉原服务器的备份。
const labelsFile = "backup-labels.state"

// maxOwnLabels 是保留的历史标识数量上限。
const maxOwnLabels = 16

// ownLabels 返回本服务器当前与以往用过的服务器标识（当前在前），并把当前标识记入历史。
// 未设置服务器名的 Docker（非 host 网络）部署以容器 ID 作主机名，每次重建容器都会变；
// 只按当前标识清理时，共用目录里旧标识的备份永远不会被清理，每次升级都多留下一批。
func (m *Module) ownLabels(current string) []string {
	path := filepath.Join(m.store.Dir(), labelsFile)
	var old []string
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &old)
	}
	out := []string{}
	if current != "" {
		out = append(out, current)
	}
	for _, l := range old {
		// 空标识会匹配所有服务器共用的旧命名，不能记作自己的标识
		if l == "" || slices.Contains(out, l) {
			continue
		}
		out = append(out, l)
	}
	if len(out) > maxOwnLabels {
		out = out[:maxOwnLabels]
	}
	if !slices.Equal(out, old) {
		if b, err := json.Marshal(out); err == nil {
			tmp := path + ".tmp"
			if os.WriteFile(tmp, b, 0o600) == nil {
				_ = os.Rename(tmp, path)
			}
		}
	}
	return out
}
