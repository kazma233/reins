// service_test.go：workspace 域入口的测试适配器（决策记录
// 2026-12-13-service-shell-test-surface.md）。inner 行为由各域既有测试守护，
// 这里只守入口内三件事：散参装配、wire 串解析报错、只读/串行入口。
package workspace

import (
	"os"
	"strings"
	"testing"
)

func TestWorkspaceServiceShell(t *testing.T) {
	store, _ := newTestStore(t, "workspace-shell")
	if err := os.WriteFile(store.ConfigPath(), []byte("mcp_paths: {}\n"), 0o644); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	svc := NewWorkspaceService(store, &SkillDiscoveryState{}, nil)

	// 正常路径：9 个位置参数装配成 RawMcpConfig——transport 在壳内解析、
	// created_at 由壳填当前时间，其余字段原样透传。
	command := "node"
	args := []string{"server.js"}
	env := map[string]string{"KEY": "value"}
	if _, err := svc.CreateWorkspaceMCP("alpha", "stdio", nil, &command, args, env, nil, nil, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	config, err := store.Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(config.Mcps) != 1 {
		t.Fatalf("应落一条登记：%+v", config.Mcps)
	}
	server := config.Mcps[0]
	if server.Name != "alpha" || server.Transport != TransportStdio {
		t.Fatalf("装配结果不符：%+v", server)
	}
	if server.CreatedAt == nil || *server.CreatedAt == 0 {
		t.Fatalf("壳应填 created_at：%+v", server)
	}
	if server.Command == nil || *server.Command != "node" || len(server.Args) != 1 || server.Args[0] != "server.js" {
		t.Fatalf("参数应原样透传：%+v", server)
	}

	// 解析报错：未知 transport 在壳内拒绝，无副作用。
	_, err = svc.CreateWorkspaceMCP("beta", "websocket", nil, nil, nil, nil, nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "未知 transport：websocket") {
		t.Fatalf("应报未知 transport：%v", err)
	}
	config, err = store.Parse()
	if err != nil {
		t.Fatalf("reparse: %v", err)
	}
	if len(config.Mcps) != 1 {
		t.Fatalf("解析报错不该落盘：%+v", config.Mcps)
	}

	// 只读来源：GetSyncSkillOptions 仅读本地缓存。
	if _, err := svc.GetSyncSkillOptions("ghost-source"); err == nil {
		t.Fatal("ghost 来源应报错")
	}
	// 没有 git 来源时全局拉取为空操作（不刷新全局时间）。
	result, err := svc.SyncSkillSources(true)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if result.Refreshed || result.FetchedAt != nil || len(result.Failed) != 0 {
		t.Fatalf("无 git 来源应跳过：%+v", result)
	}
}
