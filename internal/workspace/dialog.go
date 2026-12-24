// dialog.go：目录/文件选择器的端口化。选择行为同步阻塞，无法在测试里直接
// 驱动；Go 侧收敛成最小 DialogPort 接口由调用方注入——生产用 NSGo 原生
// picker 实现，测试用 fake。接口只承载实际调用点用到的能力，不预支完整面。
package workspace

// DialogFilter：文件选择器的扩展名过滤。
type DialogFilter struct {
	Label      string
	Extensions []string
}

// DialogOptions：一次选择对话框的全部可配置项；零值使用平台默认行为。
type DialogOptions struct {
	// Directory：初始目录（空串 = 调用方自行决定默认目录）。
	Directory string
	// FileName：预填文件名（仅 PickFile）。NSGo v0.7.0 的 PickFilesOptions
	// 没有预填文件名能力，生产适配器只能忽略；保留字段钉住端口契约。
	FileName string
	// Filters：文件类型过滤（仅 PickFile）。
	Filters []DialogFilter
}

// DialogPort：同步目录/文件选择的最小端口。ok=false 表示用户取消或无法
// 打开对话框（平台 picker 不区分「取消」与「失败」）。
type DialogPort interface {
	PickFolder(options DialogOptions) (string, bool)
	PickFile(options DialogOptions) (string, bool)
}
