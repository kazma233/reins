package agents

import (
	"embed"
	"strings"
)

// AgentSpec 图标资产：原样 SVG（品牌色或 currentColor），随二进制嵌入。
//
//go:embed icons/*.svg
var agentIconFS embed.FS

// agentIconFiles：AgentSpec.Key → 图标资产路径。新增工具时必须同时补齐图标，
// 由 agents_test 的一致性用例守住。
var agentIconFiles = map[string]string{
	"codex":     "icons/codex.svg",
	"claude":    "icons/claude.svg",
	"opencode":  "icons/opencode.svg",
	"zcode":     "icons/zcode.svg",
	"grokbuild": "icons/grokbuild.svg",
	"pi":        "icons/pi.svg",
	"dsh":       "icons/dsh.svg",
	"hermes":    "icons/hermes.svg",
}

// AgentIconSVG 返回工具图标的原样 SVG 字节；未知或未绑定工具返回 false。
func AgentIconSVG(key string) ([]byte, bool) {
	file, ok := agentIconFiles[strings.TrimSpace(key)]
	if !ok {
		return nil, false
	}
	data, err := agentIconFS.ReadFile(file)
	if err != nil {
		return nil, false
	}
	return data, true
}
