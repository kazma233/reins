package usage

// 工具栏下拉与持久偏好共用的筛选取值。
const (
	AllSources = "all"
	AllModels  = "all"
)

// Prefs 跨模式保留用量筛选：由应用根 scope 持有，进入页面时读取并在每次
// 变更后写回，因此离开再回来仍保持上次选择。
type Prefs struct {
	WindowDays int
	Source     string
	Model      string
}

// NewPrefs 返回默认筛选：今日、全部 Agent、全部模型。
func NewPrefs() *Prefs {
	return &Prefs{WindowDays: 1, Source: AllSources, Model: AllModels}
}

func (p *Prefs) setWindowDays(days int) {
	p.WindowDays = days
}

// setSource 总会重置模型：模型候选按来源切分，换来源后旧模型不再有效。
func (p *Prefs) setSource(source string) {
	p.Source = source
	p.Model = AllModels
}

func (p *Prefs) setModel(model string) {
	p.Model = model
}

func (p *Prefs) clearFilters() {
	p.setSource(AllSources)
}

func normalizePrefs(p *Prefs) *Prefs {
	if p == nil {
		return NewPrefs()
	}
	if !isUsageWindowDays(p.WindowDays) {
		p.WindowDays = 1
	}
	if p.Source == "" {
		p.Source = AllSources
	}
	if p.Model == "" {
		p.Model = AllModels
	}
	return p
}

type windowOption struct {
	Days  int
	Label string
}

var usageWindows = []windowOption{
	{Days: 1, Label: "今日"},
	{Days: 7, Label: "7 天"},
	{Days: 30, Label: "30 天"},
	{Days: 90, Label: "90 天"},
	{Days: 0, Label: "全部"},
}

func isUsageWindowDays(value int) bool {
	for _, option := range usageWindows {
		if option.Days == value {
			return true
		}
	}
	return false
}

func usageWindowLabel(days int) string {
	for _, option := range usageWindows {
		if option.Days == days {
			return option.Label
		}
	}
	return ""
}
