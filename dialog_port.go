package main

import (
	"context"
	"strings"

	"github.com/nsgo-dev/nsgo/core"

	"reins/internal/workspace"
)

// nsgoDialogPort 把 workspace.DialogPort 适配到 NSGo 原生 picker。域在 worker
// goroutine 同步调用，而 PickFiles/PickDirectories 必须在 engine goroutine 发起；
// cx.Post 负责转接，channel 把结果送回 worker，scope 销毁时经 ctx 让 worker 退出。
type nsgoDialogPort struct {
	cx  *core.Scope
	ctx context.Context
}

func NewDialogPort(cx *core.Scope) workspace.DialogPort {
	return &nsgoDialogPort{cx: cx, ctx: cx.Context()}
}

func (p *nsgoDialogPort) wait(ch <-chan string) (string, bool) {
	select {
	case path := <-ch:
		return path, path != ""
	case <-p.ctx.Done():
		return "", false
	}
}

func (p *nsgoDialogPort) PickFolder(options workspace.DialogOptions) (string, bool) {
	ch := make(chan string, 1)
	p.cx.Post(func() {
		p.cx.PickDirectories(core.PickDirectoriesOptions{Start: options.Directory}, func(dirs []core.Directory, err error) {
			if err != nil || len(dirs) == 0 {
				ch <- ""
				return
			}
			ch <- dirs[0].Path
		})
	})
	return p.wait(ch)
}

func (p *nsgoDialogPort) PickFile(options workspace.DialogOptions) (string, bool) {
	ch := make(chan string, 1)
	var types []string
	for _, filter := range options.Filters {
		for _, extension := range filter.Extensions {
			extension = strings.TrimSpace(strings.TrimPrefix(extension, "*."))
			if extension != "" {
				types = append(types, "."+extension)
			}
		}
	}
	start := options.Directory
	p.cx.Post(func() {
		p.cx.PickFiles(core.PickFilesOptions{Start: start, Types: types}, func(files []core.File, err error) {
			if err != nil || len(files) == 0 {
				ch <- ""
				return
			}
			ch <- files[0].Path
		})
	})
	return p.wait(ch)
}
