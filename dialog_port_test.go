package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	"reins/internal/workspace"
)

// pickerToolbar 是探测 picker 端口的工具栏：两个按钮在 worker 里经 port 弹系统
// 选择器并把结果写进状态文本，供端口绑在主视图 scope 的各接线共用。
func pickerToolbar(cx *core.Scope, port workspace.DialogPort, dir string) core.Node {
	status := core.NewSignal(cx, "")
	report := func(kind, path string, ok bool) {
		cx.Post(func() {
			if !ok || path == "" {
				status.Set(kind + "-cancelled")
				return
			}
			status.Set(kind + ":" + path)
		})
	}
	return core.View{
		Style: ui.FillRest.Merge(core.Style{Direction: core.Column}),
		Children: []core.Node{shared.PageBody(shared.Toolbar(
			ui.Button{Text: "pick folder", TestID: "pick-folder", OnPress: func() {
				shared.RunWorker(cx, func() error {
					path, ok := port.PickFolder(workspace.DialogOptions{Directory: dir})
					report("folder", path, ok)
					return nil
				}, func(error) {})
			}},
			ui.Button{Text: "pick file", TestID: "pick-file", OnPress: func() {
				shared.RunWorker(cx, func() error {
					path, ok := port.PickFile(workspace.DialogOptions{Directory: dir, Filters: []workspace.DialogFilter{{Label: "JSON", Extensions: []string{"json"}}}})
					report("file", path, ok)
					return nil
				}, func(error) {})
			}},
			core.Text{ContentFunc: status.Get, Style: core.Style{FontSize: 13, FontWeight: ui.Regular, Color: core.ColorText}},
		))},
	}
}

// pickFakes 让 app 的选择器固定返回 dir，并顺带校验起始目录与文件类型过滤被原样传递。
func pickFakes(app *nsgotest.App, t *testing.T, dir, file string) {
	t.Helper()
	app.PickDirectories = func(r nsgotest.DirectoryPick) []core.Directory {
		if r.Start != dir {
			t.Errorf("directory start=%q want %q", r.Start, dir)
		}
		return []core.Directory{{Path: dir}}
	}
	app.PickFiles = func(r nsgotest.FilePick) []core.File {
		if r.Start != dir {
			t.Errorf("file start=%q want %q", r.Start, dir)
		}
		if len(r.Types) != 1 || r.Types[0] != ".json" {
			t.Errorf("file types=%v want [.json]", r.Types)
		}
		return []core.File{{Path: file}}
	}
}

func TestNSGODialogPortBridgesFolderAndFilePickers(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "batch.json")
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Func(func(cx *core.Scope) core.Node { return pickerToolbar(cx, NewDialogPort(cx), dir) })
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	pickFakes(app, t, dir, file)
	app.Press("id:pick-folder")
	app.WaitFor("text:folder:"+dir, time.Second)
	app.Press("id:pick-file")
	app.WaitFor("text:file:"+file, time.Second)
}

// TestNSGODialogPortBoundToMainViewScopeDeliversPicks 走生产接线路径：端口绑在
// 主视图 scope、主窗口经 SetMainView 打开；不能绑 app scope，否则 Windows/Linux
// 的系统对话框以隐藏 root 窗口为 owner、失去对主窗口的模态。
func TestNSGODialogPortBoundToMainViewScopeDeliversPicks(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "batch.json")
	app := nsgotest.StartApp(t, func(app *core.Scope) {
		nsgo.SetMainView(app, func(cx *core.Scope) core.Node {
			return pickerToolbar(cx, NewDialogPort(cx), dir)
		})
	}, nsgotest.Size(1200, 800), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	pickFakes(app, t, dir, file)
	app.Press("id:pick-folder")
	app.WaitFor("text:folder:"+dir, time.Second)
	app.Press("id:pick-file")
	app.WaitFor("text:file:"+file, time.Second)
}

// TestNSGODialogPortReportsCancelledPick 验证用户取消（fake 返回空结果）时端口
// 报 ok=false，工具栏原位落 cancelled 状态而不是空路径成功。
func TestNSGODialogPortReportsCancelledPick(t *testing.T) {
	dir := t.TempDir()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return pickerToolbar(cx, NewDialogPort(cx), dir)
	}, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
	app.PickDirectories = func(r nsgotest.DirectoryPick) []core.Directory { return nil }
	app.Press("id:pick-folder")
	app.WaitFor("text:folder-cancelled", time.Second)
	app.PickFiles = func(r nsgotest.FilePick) []core.File { return nil }
	app.Press("id:pick-file")
	app.WaitFor("text:file-cancelled", time.Second)
}

func TestNSGODialogPortReturnsCancelledWhenScopeContextDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	port := &nsgoDialogPort{ctx: ctx}
	ch := make(chan string, 1)
	if path, ok := port.wait(ch); ok || path != "" {
		t.Fatalf("disposed scope wait = (%q, %v), want cancelled", path, ok)
	}
}
