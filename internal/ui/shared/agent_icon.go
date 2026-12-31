package shared

import (
	"sync"

	"github.com/nsgo-dev/nsgo/core"

	"reins/internal/agents"
)

var (
	agentIconMu    sync.Mutex
	agentIconCache = map[string]*core.SVG{}
)

// agentIconSVG 解析并缓存一个工具图标；未知工具返回 nil。
func agentIconSVG(key string) *core.SVG {
	agentIconMu.Lock()
	defer agentIconMu.Unlock()
	if svg, ok := agentIconCache[key]; ok {
		return svg
	}
	data, ok := agents.AgentIconSVG(key)
	if !ok {
		return nil
	}
	svg, err := core.ParseSVG(data)
	if err != nil {
		return nil
	}
	agentIconCache[key] = svg
	return svg
}

// AgentIcon 渲染一个工具图标（装饰性，无工具绑定/未知工具不渲染）。
func AgentIcon(key string, size core.Points) core.Node {
	svg := agentIconSVG(key)
	if svg == nil {
		return core.Group(nil)
	}
	if size <= 0 {
		size = 14
	}
	return core.Icon{
		SVG:   svg,
		Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink},
	}
}

// SourceAppIcon 按会话来源 id 渲染对应工具图标；未知来源不渲染。
func SourceAppIcon(sourceApp agents.SourceApp, size core.Points) core.Node {
	spec := agents.SpecBySourceApp(sourceApp)
	if spec == nil {
		return core.Group(nil)
	}
	return AgentIcon(spec.Key, size)
}
