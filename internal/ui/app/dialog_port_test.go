package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	"reins/internal/workspace"
)

func TestNSGODialogPortBridgesFolderAndFilePickers(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "batch.json")
	var port workspace.DialogPort
	root := func(cx *core.Scope) core.Node {
		port = NewDialogPort(cx)
		return core.Func(func(cx *core.Scope) core.Node {
			status := core.NewSignal(cx, "")
			return core.View{
				Style: ui.FillRest.Merge(core.Style{Direction: core.Column}),
				Children: []core.Node{shared.PageBody(shared.Toolbar(
					ui.Button{Text: "pick folder", TestID: "pick-folder", OnPress: func() {
						shared.RunWorker(cx, func() error {
							path, ok := port.PickFolder(workspace.DialogOptions{Directory: dir})
							cx.Post(func() {
								if !ok || path == "" {
									status.Set("folder-cancelled")
								} else {
									status.Set("folder:" + path)
								}
							})
							return nil
						}, func(error) {})
					}},
					ui.Button{Text: "pick file", TestID: "pick-file", OnPress: func() {
						shared.RunWorker(cx, func() error {
							path, ok := port.PickFile(workspace.DialogOptions{Directory: dir, Filters: []workspace.DialogFilter{{Label: "JSON", Extensions: []string{"json"}}}})
							cx.Post(func() {
								if !ok || path == "" {
									status.Set("file-cancelled")
								} else {
									status.Set("file:" + path)
								}
							})
							return nil
						}, func(error) {})
					}},
					core.Text{ContentFunc: status.Get, Style: core.Style{FontSize: 13, FontWeight: ui.Regular, Color: core.ColorText}},
				))},
			}
		})
	}
	app := nsgotest.Start(t, root, nsgotest.Size(1200, 800), nsgotest.Idiom(core.IdiomDesktop))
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
	app.Press("id:pick-folder")
	app.WaitFor("text:folder:"+dir, time.Second)
	app.Press("id:pick-file")
	app.WaitFor("text:file:"+file, time.Second)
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
