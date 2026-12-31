package shared

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"

	"reins/internal/agents"
)

// 全部工具图标都必须能被 NSGo SVG 解析器接受。
func TestAgentIconsParse(t *testing.T) {
	for i := range agents.AgentSpecs {
		spec := &agents.AgentSpecs[i]
		if svg := agentIconSVG(spec.Key); svg == nil {
			t.Fatalf("工具 %s 的图标无法解析", spec.Key)
		}
		if node := AgentIcon(spec.Key, 14); node == nil {
			t.Fatalf("工具 %s 的图标节点为空", spec.Key)
		}
	}
	if svg := agentIconSVG("nope"); svg != nil {
		t.Fatal("未知工具不应解析出图标")
	}
	if node, ok := AgentIcon("nope", 14).(core.Group); !ok || len(node) != 0 {
		t.Fatalf("未知工具应渲染空组：%#v", node)
	}
	if node, ok := SourceAppIcon(agents.SourceCodex, 14).(core.Icon); !ok || node.SVG == nil {
		t.Fatal("codex 来源应渲染图标")
	}
}
