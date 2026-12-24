package workspace

import (
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"reins/internal/ui/shared"
	domain "reins/internal/workspace"
)

type assocRowOutcome struct {
	Tone  string // success | failure
	Label string
	Text  string
}

type assocRowContent struct {
	Loading bool
	Loaded  bool
	Error   string
	Links   []domain.SkillLinkAssociation
}

type assocCounts struct {
	Add     int
	Remove  int
	Refresh int
}

type assocRow struct {
	PathID      string
	Dir         string
	Counts      *assocCounts
	Skipped     bool
	StatusLabel string
	Conflicts   []domain.SourceSyncConflict
	RemoveLinks []domain.SkillSyncItem
	Outcome     *assocRowOutcome
}

type assocReadResult struct {
	UpdateOK bool
	RemoveOK bool
	Failures []string
}

type assocUpdateResponse struct {
	Preview *domain.SourceAssociatedUpdatePreview
	Err     error
	Skipped bool
}

type assocRemovalResponse struct {
	Preview *domain.SourceAssociatedRemovalPreview
	Err     error
}

type sourceAssociatedDialog struct {
	cx  *core.Scope
	vm  *workspaceVM
	api API

	open        *core.Signal[bool]
	sourceID    *core.Signal[string]
	sourceType  *core.Signal[string]
	sourceLabel *core.Signal[string]

	loading           *core.Signal[bool]
	pulling           *core.Signal[bool]
	forcePulling      *core.Signal[bool]
	cancelled         *core.Signal[bool]
	err               *core.Signal[string]
	refreshError      *core.Signal[string]
	updateFailed      *core.Signal[bool]
	degradedReason    *core.Signal[string]
	updatePreview     *core.Signal[*domain.SourceAssociatedUpdatePreview]
	removePreview     *core.Signal[*domain.SourceAssociatedRemovalPreview]
	pullDismissed     *core.Signal[bool]
	pullDismissedNote *core.Signal[string]
	loadGuard         shared.Guard

	applying *core.Signal[bool]
	outcomes *core.Signal[map[string]assocRowOutcome]

	expanded        *core.Signal[map[string]bool]
	rowContent      *core.Signal[map[string]assocRowContent]
	rowContentGuard shared.Guard
	rowTokens       map[string]uint64
	contentEpoch    uint64

	removalOpen   *core.Signal[bool]
	removalKind   *core.Signal[string] // all | path | skill
	removalPathID *core.Signal[string]
	removalSkill  *core.Signal[string]
	removalDest   *core.Signal[string]
	removalErr    *core.Signal[string]
	removing      *core.Signal[bool]
}

func newSourceAssociatedDialog(cx *core.Scope, vm *workspaceVM) *sourceAssociatedDialog {
	return &sourceAssociatedDialog{
		cx:                cx,
		vm:                vm,
		api:               vm.api,
		open:              core.NewSignal(cx, false),
		sourceID:          core.NewSignal(cx, ""),
		sourceType:        core.NewSignal(cx, ""),
		sourceLabel:       core.NewSignal(cx, ""),
		loading:           core.NewSignal(cx, false),
		pulling:           core.NewSignal(cx, false),
		forcePulling:      core.NewSignal(cx, false),
		cancelled:         core.NewSignal(cx, false),
		err:               core.NewSignal(cx, ""),
		refreshError:      core.NewSignal(cx, ""),
		updateFailed:      core.NewSignal(cx, false),
		degradedReason:    core.NewSignal(cx, ""),
		updatePreview:     newAnySignal[*domain.SourceAssociatedUpdatePreview](cx, nil),
		removePreview:     newAnySignal[*domain.SourceAssociatedRemovalPreview](cx, nil),
		pullDismissed:     core.NewSignal(cx, false),
		pullDismissedNote: core.NewSignal(cx, ""),
		applying:          core.NewSignal(cx, false),
		outcomes:          newAnySignal[map[string]assocRowOutcome](cx, map[string]assocRowOutcome{}),
		expanded:          newAnySignal[map[string]bool](cx, map[string]bool{}),
		rowContent:        newAnySignal[map[string]assocRowContent](cx, map[string]assocRowContent{}),
		rowTokens:         map[string]uint64{},
		removalOpen:       core.NewSignal(cx, false),
		removalKind:       core.NewSignal(cx, ""),
		removalPathID:     core.NewSignal(cx, ""),
		removalSkill:      core.NewSignal(cx, ""),
		removalDest:       core.NewSignal(cx, ""),
		removalErr:        core.NewSignal(cx, ""),
		removing:          core.NewSignal(cx, false),
	}
}

func (d *sourceAssociatedDialog) busy() bool {
	return d.loading.Get() || d.pulling.Get() || d.applying.Get() || d.removing.Get()
}

func (d *sourceAssociatedDialog) dialogBusy() bool {
	return d.loading.Get() || d.pulling.Get() || d.applying.Get() || d.removing.Get()
}

func (d *sourceAssociatedDialog) openDialog(source domain.SkillSourceConfigView) {
	if d.vm.running.GetUntracked() {
		return
	}
	d.loadGuard.Invalidate()
	d.rowContentGuard.Invalidate()
	d.rowTokens = map[string]uint64{}
	d.sourceID.Set(source.ID)
	d.sourceType.Set(source.Type)
	d.sourceLabel.Set(source.Label)
	d.loading.Set(false)
	d.pulling.Set(false)
	d.forcePulling.Set(false)
	d.cancelled.Set(false)
	d.err.Set("")
	d.refreshError.Set("")
	d.updateFailed.Set(false)
	d.degradedReason.Set("")
	d.updatePreview.Set(nil)
	d.removePreview.Set(nil)
	d.pullDismissed.Set(false)
	d.pullDismissedNote.Set("")
	d.outcomes.Set(map[string]assocRowOutcome{})
	d.expanded.Set(map[string]bool{})
	d.rowContent.Set(map[string]assocRowContent{})
	d.applying.Set(false)
	d.removing.Set(false)
	d.removalOpen.Set(false)
	d.removalErr.Set("")
	d.open.Set(true)
	d.loadPreviews("auto", false)
}

func (d *sourceAssociatedDialog) close() {
	if d.dialogBusy() || d.removalOpen.GetUntracked() {
		return
	}
	d.loadGuard.Invalidate()
	d.rowContentGuard.Invalidate()
	d.rowTokens = map[string]uint64{}
	d.loading.Set(false)
	d.pulling.Set(false)
	d.forcePulling.Set(false)
	d.cancelled.Set(false)
	d.err.Set("")
	d.refreshError.Set("")
	d.updateFailed.Set(false)
	d.degradedReason.Set("")
	d.updatePreview.Set(nil)
	d.removePreview.Set(nil)
	d.pullDismissed.Set(false)
	d.pullDismissedNote.Set("")
	d.outcomes.Set(map[string]assocRowOutcome{})
	d.expanded.Set(map[string]bool{})
	d.rowContent.Set(map[string]assocRowContent{})
	d.applying.Set(false)
	d.removing.Set(false)
	d.removalOpen.Set(false)
	d.removalErr.Set("")
	d.open.Set(false)
	d.sourceID.Set("")
	d.sourceType.Set("")
	d.sourceLabel.Set("")
}

func (d *sourceAssociatedDialog) startRead(seq uint64, sourceID string, background, skipUpdate bool, done func(assocReadResult)) {
	api := d.api
	scopedAction(d.cx, func() (struct {
		upd assocUpdateResponse
		rem assocRemovalResponse
	}, error) {
		var result struct {
			upd assocUpdateResponse
			rem assocRemovalResponse
		}
		var wg sync.WaitGroup
		if !skipUpdate {
			wg.Add(1)
			go func() {
				defer wg.Done()
				preview, err := api.PreviewSourceAssociatedUpdate(sourceID)
				result.upd = assocUpdateResponse{Preview: preview, Err: err}
			}()
		} else {
			result.upd = assocUpdateResponse{Skipped: true}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			preview, err := api.PreviewSourceAssociatedRemoval(sourceID)
			result.rem = assocRemovalResponse{Preview: preview, Err: err}
		}()
		wg.Wait()
		return result, nil
	}, func(result struct {
		upd assocUpdateResponse
		rem assocRemovalResponse
	}, _ error) {
		if !d.loadGuard.Is(seq) {
			return
		}
		out := assocReadResult{}
		if !result.upd.Skipped {
			if result.upd.Err != nil {
				d.updateFailed.Set(true)
				d.degradedReason.Set(shared.ExtractErrorMessage(result.upd.Err, "来源不可发现。"))
				out.Failures = append(out.Failures, shared.ExtractErrorMessage(result.upd.Err, "读取来源更新预演失败。"))
			} else {
				d.updatePreview.Set(result.upd.Preview)
				d.updateFailed.Set(false)
				d.degradedReason.Set("")
				out.UpdateOK = true
			}
		}
		if result.rem.Err != nil {
			out.Failures = append(out.Failures, "读取来源移除预演失败。")
		} else {
			d.removePreview.Set(result.rem.Preview)
			out.RemoveOK = true
		}
		done(out)
	})
}

func (d *sourceAssociatedDialog) cacheState() domain.SkillSourceCacheState {
	if d.updateFailed.Get() {
		return ""
	}
	preview := d.updatePreview.Get()
	if preview == nil {
		return ""
	}
	return preview.CacheState
}

func (d *sourceAssociatedDialog) loadPreviews(pull string, background bool) {
	sourceID := d.sourceID.GetUntracked()
	if sourceID == "" {
		return
	}
	seq := d.loadGuard.Next()
	if !background {
		d.loading.Set(true)
		d.err.Set("")
		d.cancelled.Set(false)
		d.refreshError.Set("")
		d.pullDismissed.Set(false)
		d.pullDismissedNote.Set("")
		d.outcomes.Set(map[string]assocRowOutcome{})
	}
	skipUpdate := background && d.updateFailed.GetUntracked()
	d.startRead(seq, sourceID, background, skipUpdate, func(result assocReadResult) {
		if background {
			if len(result.Failures) > 0 {
				d.refreshError.Set("后台刷新预演失败：" + strings.Join(result.Failures, "；") + " 再次改动或重开弹窗会重试。")
			} else {
				d.refreshError.Set("")
			}
			return
		}
		d.loading.Set(false)
		if len(result.Failures) > 0 && d.updatePreview.GetUntracked() == nil && d.removePreview.GetUntracked() == nil {
			message := strings.Join(result.Failures, "；")
			if message == "" {
				message = "读取来源预演失败。"
			}
			d.err.Set(message)
			return
		}
		if result.UpdateOK || result.RemoveOK {
			d.vm.reload(d.vm.cx, true, nil)
		}
		sourceType := d.sourceType.GetUntracked()
		if sourceType != "git" || d.updateFailed.GetUntracked() {
			return
		}
		preview := d.updatePreview.GetUntracked()
		if preview == nil {
			return
		}
		state := preview.CacheState
		if state == "" {
			return
		}
		if pull != "force" {
			if state == domain.SkillSourceCacheFresh {
				return
			}
			if d.pullDismissed.GetUntracked() {
				return
			}
		}
		if pull == "force" || state != domain.SkillSourceCacheFresh {
			d.pullThenReread(seq, sourceID, pull)
		}
	})
}

func (d *sourceAssociatedDialog) pullThenReread(seq uint64, sourceID, pull string) {
	if !d.loadGuard.Is(seq) {
		return
	}
	d.pulling.Set(true)
	d.forcePulling.Set(pull == "force")
	api := d.api
	scopedAction(d.cx, func() (*domain.SkillSourceRefreshResult, error) {
		return api.RefreshGitSkillSource(sourceID)
	}, func(result *domain.SkillSourceRefreshResult, err error) {
		if !d.loadGuard.Is(seq) {
			return
		}
		if err != nil {
			d.settlePull(shared.ExtractErrorMessage(err, "拉取来源失败。"), false)
			return
		}
		if result != nil && result.Cancelled {
			d.settlePull("已取消", true)
			return
		}
		d.startRead(seq, sourceID, true, false, func(read assocReadResult) {
			if !d.loadGuard.Is(seq) {
				return
			}
			d.pulling.Set(false)
			d.forcePulling.Set(false)
			if len(read.Failures) > 0 {
				d.refreshError.Set("后台刷新预演失败：" + strings.Join(read.Failures, "；") + " 再次改动或重开弹窗会重试。")
			} else {
				d.refreshError.Set("")
			}
			d.invalidateRowContent()
		})
	})
}

func (d *sourceAssociatedDialog) settlePull(reason string, wasCancelled bool) {
	d.pulling.Set(false)
	d.forcePulling.Set(false)
	state := d.cacheState()
	if state == domain.SkillSourceCacheMissing {
		if wasCancelled {
			d.cancelled.Set(true)
		} else {
			d.err.Set("拉取最新内容失败：" + reason)
		}
		return
	}
	note := "已取消拉取，当前显示的是本地缓存。"
	if !wasCancelled {
		note = "拉取最新内容失败：" + reason + " 当前显示的是本地缓存。"
	}
	d.pullDismissed.Set(true)
	d.pullDismissedNote.Set(note)
}

func (d *sourceAssociatedDialog) cancelFetch() {
	api := d.api
	scopedAction(d.cx, func() (bool, error) {
		return true, api.CancelSkillSourceFetch()
	}, func(bool, error) {})
}

func (d *sourceAssociatedDialog) pullWithoutContent() bool {
	return d.pulling.Get() && d.cacheState() == domain.SkillSourceCacheMissing
}

func (d *sourceAssociatedDialog) pullNotice() string {
	if !d.pulling.Get() || d.pullWithoutContent() {
		return ""
	}
	if d.forcePulling.Get() {
		return "正在强制拉取最新内容，当前显示的是本地缓存。"
	}
	return "本地缓存已到刷新时间，正在后台拉取最新内容，当前显示的是本地缓存。"
}

func (d *sourceAssociatedDialog) staleNotice() string {
	if !d.pullDismissed.Get() {
		return ""
	}
	if d.cacheState() != domain.SkillSourceCacheStale {
		return ""
	}
	return d.pullDismissedNote.Get() + "本次打开不再自动拉取，需要最新内容请点「强制刷新」。"
}

func (d *sourceAssociatedDialog) degraded() bool {
	return d.updateFailed.Get() && !d.loading.Get()
}

func (d *sourceAssociatedDialog) rows() []assocRow {
	updatePreview := d.updatePreview.Get()
	removePreview := d.removePreview.Get()
	outcomes := d.outcomes.Get()
	removeByPath := map[string][]domain.SkillSyncItem{}
	if removePreview != nil {
		for _, path := range removePreview.Paths {
			removeByPath[path.PathID] = path.Links
		}
	}
	rows := make([]assocRow, 0)
	seen := map[string]bool{}
	if updatePreview != nil {
		for _, path := range updatePreview.Paths {
			seen[path.PathID] = true
			counts := &assocCounts{Add: path.AddCount, Remove: path.RemoveCount, Refresh: path.RefreshCount}
			row := assocRow{
				PathID: path.PathID, Dir: path.Dir, Counts: counts,
				Skipped: path.SkipReason != "", StatusLabel: skipReasonLabel(path.SkipReason),
				Conflicts: path.Conflicts, RemoveLinks: removeByPath[path.PathID],
			}
			if outcome, ok := outcomes[path.PathID]; ok {
				copy := outcome
				row.Outcome = &copy
			}
			rows = append(rows, row)
		}
	}
	if removePreview != nil {
		for _, path := range removePreview.Paths {
			if seen[path.PathID] {
				continue
			}
			row := assocRow{PathID: path.PathID, Dir: path.Dir, RemoveLinks: path.Links}
			if outcome, ok := outcomes[path.PathID]; ok {
				copy := outcome
				row.Outcome = &copy
			}
			rows = append(rows, row)
		}
	}
	return rows
}

func (d *sourceAssociatedDialog) summary() assocCounts {
	var summary assocCounts
	for _, row := range d.rows() {
		if row.Skipped || row.Counts == nil {
			continue
		}
		summary.Add += row.Counts.Add
		summary.Remove += row.Counts.Remove
		summary.Refresh += row.Counts.Refresh
	}
	return summary
}

func (d *sourceAssociatedDialog) removableStats() (links, rowCount int) {
	for _, row := range d.rows() {
		if row.Skipped {
			continue
		}
		if len(row.RemoveLinks) > 0 {
			rowCount++
			links += len(row.RemoveLinks)
		}
	}
	return links, rowCount
}

func (d *sourceAssociatedDialog) warnings() []string {
	out := []string{}
	if preview := d.updatePreview.Get(); preview != nil {
		out = append(out, preview.Warnings...)
	}
	if preview := d.removePreview.Get(); preview != nil {
		out = append(out, preview.Warnings...)
	}
	return out
}

func (d *sourceAssociatedDialog) toggleRow(pathID string) {
	expanded := d.expanded.GetUntracked()
	next := map[string]bool{}
	for key, value := range expanded {
		next[key] = value
	}
	next[pathID] = !next[pathID]
	d.expanded.Set(next)
	if next[pathID] {
		d.ensureRowContent(pathID)
	}
}

func (d *sourceAssociatedDialog) isExpanded(pathID string) bool {
	return d.expanded.Get()[pathID]
}

func (d *sourceAssociatedDialog) ensureRowContent(pathID string) {
	contents := d.rowContent.GetUntracked()
	if existing, ok := contents[pathID]; ok && (existing.Loading || existing.Loaded) {
		return
	}
	seq := d.rowContentGuard.Next()
	d.rowTokens[pathID] = seq
	next := map[string]assocRowContent{}
	for key, value := range contents {
		next[key] = value
	}
	next[pathID] = assocRowContent{Loading: true}
	d.rowContent.Set(next)
	sourceID := d.sourceID.GetUntracked()
	api := d.api
	scopedAction(d.cx, func() (*domain.SkillPathContent, error) {
		return api.GetSkillPathContent(pathID)
	}, func(content *domain.SkillPathContent, err error) {
		if d.rowTokens[pathID] != seq {
			return
		}
		current := d.rowContent.GetUntracked()
		updated := map[string]assocRowContent{}
		for key, value := range current {
			updated[key] = value
		}
		if err != nil {
			updated[pathID] = assocRowContent{Error: shared.ExtractErrorMessage(err, "读取路径内容失败。")}
			d.rowContent.Set(updated)
			return
		}
		links := make([]domain.SkillLinkAssociation, 0)
		if content != nil {
			for _, link := range content.Links {
				for _, matched := range link.MatchedSourceIDs {
					if matched == sourceID {
						links = append(links, link)
						break
					}
				}
			}
		}
		updated[pathID] = assocRowContent{Loaded: true, Links: links}
		d.rowContent.Set(updated)
	})
}

func (d *sourceAssociatedDialog) invalidateRowContent() {
	d.rowContentGuard.Invalidate()
	d.rowTokens = map[string]uint64{}
	d.rowContent.Set(map[string]assocRowContent{})
	for _, row := range d.rows() {
		if d.isExpanded(row.PathID) {
			d.ensureRowContent(row.PathID)
		}
	}
}

func (d *sourceAssociatedDialog) afterMutate(done func()) {
	d.invalidateRowContent()
	d.loadPreviews("auto", true)
	d.vm.reload(d.vm.cx, true, func() {
		if !d.cx.Disposed() && done != nil {
			done()
		}
	})
}

func (d *sourceAssociatedDialog) handleApply() {
	if d.busy() || d.cancelled.GetUntracked() || d.updatePreview.GetUntracked() == nil {
		return
	}
	targets := make([]assocRow, 0)
	for _, row := range d.rows() {
		if !row.Skipped && row.Counts != nil {
			targets = append(targets, row)
		}
	}
	if len(targets) == 0 {
		return
	}
	attempted := map[string]bool{}
	for _, row := range targets {
		attempted[row.PathID] = true
	}
	sourceID := d.sourceID.GetUntracked()
	d.applying.Set(true)
	d.err.Set("")
	d.outcomes.Set(map[string]assocRowOutcome{})
	api := d.api
	scopedAction(d.cx, func() ([]domain.SkillDistributionReceipt, error) {
		return api.UpdateSourceAssociated(sourceID)
	}, func(receipts []domain.SkillDistributionReceipt, err error) {
		if err != nil {
			d.applying.Set(false)
			d.err.Set(shared.ExtractErrorMessage(err, "更新失败。"))
			return
		}
		next := map[string]assocRowOutcome{}
		for _, receipt := range receipts {
			if !attempted[receipt.PathID] {
				continue
			}
			if applied := appliedDistributionOf(receipt); applied != nil {
				next[receipt.PathID] = assocRowOutcome{Tone: "success", Label: "已更新", Text: applied.Summary}
				continue
			}
			if failure := distributionFailureOf(receipt, "已跳过", "更新失败"); failure != nil {
				next[receipt.PathID] = assocRowOutcome{Tone: "failure", Label: failure.Label, Text: failure.Text}
			}
		}
		d.outcomes.Set(next)
		d.afterMutate(func() { d.applying.Set(false) })
	})
}

func (d *sourceAssociatedDialog) askRemoveAll() {
	if d.busy() {
		return
	}
	links, _ := d.removableStats()
	if links == 0 {
		return
	}
	d.removalErr.Set("")
	d.removalKind.Set("all")
	d.removalPathID.Set("")
	d.removalSkill.Set("")
	d.removalDest.Set("")
	d.removalOpen.Set(true)
}

func (d *sourceAssociatedDialog) askRemovePath(row assocRow) {
	if d.busy() || row.Skipped || len(row.RemoveLinks) == 0 {
		return
	}
	d.removalErr.Set("")
	d.removalKind.Set("path")
	d.removalPathID.Set(row.PathID)
	d.removalSkill.Set("")
	d.removalDest.Set("")
	d.removalOpen.Set(true)
}

func (d *sourceAssociatedDialog) askRemoveSkill(pathID string, link domain.SkillLinkAssociation) {
	if d.busy() || d.removing.GetUntracked() {
		return
	}
	d.removalErr.Set("")
	d.removalKind.Set("skill")
	d.removalPathID.Set(pathID)
	d.removalSkill.Set(link.SkillName)
	d.removalDest.Set(link.DestinationPath)
	d.removalOpen.Set(true)
}

func (d *sourceAssociatedDialog) closeRemovalConfirm() {
	if d.removing.GetUntracked() {
		return
	}
	d.removalOpen.Set(false)
	d.removalErr.Set("")
}

func (d *sourceAssociatedDialog) removalTitle() string {
	switch d.removalKind.Get() {
	case "all":
		return "全部移除"
	case "path":
		return "移除路径关联: " + d.removalPathID.Get()
	case "skill":
		return "移除链接: " + d.removalSkill.Get()
	default:
		return ""
	}
}

func (d *sourceAssociatedDialog) removalDescription() string {
	switch d.removalKind.Get() {
	case "all":
		links, rowCount := d.removableStats()
		return "将从 " + itoa(rowCount) + " 条技能路径移除该来源的全部 " + itoa(links) + " 个目录链接。只删链接，来源目录、真实目录和普通文件不会被删除。"
	case "path":
		pathID := d.removalPathID.Get()
		count := 0
		for _, row := range d.rows() {
			if row.PathID == pathID {
				count = len(row.RemoveLinks)
			}
		}
		return "将移除该路径上指向本来源的 " + itoa(count) + " 个目录链接。只删链接，真实目录和普通文件不会被删除。"
	case "skill":
		return "将删除「" + d.removalDest.Get() + "」的目录链接。单路径移除不是永久排除，「开始更新」仍会按来源规则装回。"
	default:
		return ""
	}
}

type assocRemovalOutcome struct {
	PathID string
	Err    error
}

func (d *sourceAssociatedDialog) confirmRemoval() {
	kind := d.removalKind.GetUntracked()
	sourceID := d.sourceID.GetUntracked()
	if kind == "" || sourceID == "" || d.removing.GetUntracked() {
		return
	}
	d.removing.Set(true)
	d.removalErr.Set("")
	api := d.api
	if kind == "skill" {
		pathID := d.removalPathID.GetUntracked()
		skillName := d.removalSkill.GetUntracked()
		scopedAction(d.cx, func() (*domain.SkillSyncItem, error) {
			return api.RemoveSkillPathEntry(pathID, skillName, domain.SkillPathEntryLink)
		}, func(item *domain.SkillSyncItem, err error) {
			if err != nil {
				d.removing.Set(false)
				d.removalErr.Set(shared.ExtractErrorMessage(err, "移除失败。"))
				return
			}
			name := skillName
			if item != nil && item.SkillName != "" {
				name = item.SkillName
			}
			outcomes := map[string]assocRowOutcome{}
			for key, value := range d.outcomes.GetUntracked() {
				outcomes[key] = value
			}
			outcomes[pathID] = assocRowOutcome{Tone: "success", Label: "已移除", Text: "移除链接 " + name}
			d.outcomes.Set(outcomes)
			d.removalOpen.Set(false)
			d.removalErr.Set("")
			d.afterMutate(func() { d.removing.Set(false) })
		})
		return
	}
	targets := make([]string, 0)
	if kind == "all" {
		for _, row := range d.rows() {
			if !row.Skipped && len(row.RemoveLinks) > 0 {
				targets = append(targets, row.PathID)
			}
		}
	} else {
		targets = append(targets, d.removalPathID.GetUntracked())
	}
	scopedAction(d.cx, func() ([]assocRemovalOutcome, error) {
		results := make([]assocRemovalOutcome, 0, len(targets))
		for _, pathID := range targets {
			_, err := api.RemoveSourceSync(sourceID, []string{pathID})
			results = append(results, assocRemovalOutcome{PathID: pathID, Err: err})
		}
		return results, nil
	}, func(results []assocRemovalOutcome, err error) {
		if err != nil {
			d.removing.Set(false)
			d.removalErr.Set(shared.ExtractErrorMessage(err, "移除失败。"))
			return
		}
		current := map[string]assocRowOutcome{}
		for key, value := range d.outcomes.GetUntracked() {
			current[key] = value
		}
		for _, result := range results {
			if result.Err != nil {
				current[result.PathID] = assocRowOutcome{
					Tone: "failure", Label: "移除失败",
					Text: shared.ExtractErrorMessage(result.Err, "移除失败。"),
				}
			} else {
				delete(current, result.PathID)
			}
		}
		d.outcomes.Set(current)
		d.removalOpen.Set(false)
		d.removalErr.Set("")
		d.afterMutate(func() { d.removing.Set(false) })
	})
}

func (d *sourceAssociatedDialog) node() core.Node {
	measuredTotal := func() int {
		links, _ := d.removableStats()
		return links
	}
	footer := []core.Node{
		ui.Button{
			TextFunc: func() string { return "全部移除 (" + itoa(measuredTotal()) + ")" },
			Variant:  ui.ButtonDanger, TestID: "source-associated-remove-all",
			Disabled: func() bool { return d.dialogBusy() || measuredTotal() == 0 },
			OnPress:  d.askRemoveAll,
		},
		shared.Spacer(),
		core.Show{When: func() bool { return d.pulling.Get() && d.sourceType.Get() == "git" }, Then: func(*core.Scope) core.Node {
			return ui.Button{Text: "取消拉取", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "source-associated-cancel-fetch", OnPress: d.cancelFetch}
		}},
		core.Show{When: func() bool { return d.sourceType.Get() == "git" && !d.degraded() }, Then: func(*core.Scope) core.Node {
			return ui.Button{Text: "强制刷新", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "source-associated-force-refresh",
				Disabled: d.dialogBusy, OnPress: func() { d.loadPreviews("force", false) }}
		}},
		core.Show{When: func() bool { return !d.degraded() }, Then: func(*core.Scope) core.Node {
			return ui.Button{
				TextFunc: func() string {
					if d.applying.Get() {
						return "更新中..."
					}
					count := 0
					for _, row := range d.rows() {
						if !row.Skipped && row.Counts != nil {
							count++
						}
					}
					return "开始更新 (" + itoa(count) + ")"
				},
				Variant: ui.ButtonPrimary, TestID: "source-associated-update",
				Busy: func() bool { return d.applying.Get() },
				Disabled: func() bool {
					if d.dialogBusy() || d.cancelled.Get() {
						return true
					}
					count := 0
					for _, row := range d.rows() {
						if !row.Skipped && row.Counts != nil {
							count++
						}
					}
					return count == 0
				},
				OnPress: d.handleApply,
			}
		}},
	}
	dialog := shared.Dialog(shared.DialogProps{
		Open: func() bool { return d.open.Get() },
		OnOpenChange: func(open bool) {
			if !open {
				d.close()
			}
		},
		TestID:      "source-associated-dialog",
		CloseTestID: "source-associated-close",
		Width:       shared.DialogWidthWide,
		Busy:        d.dialogBusy,
		Eyebrow:     "来源更新",
		TitleFunc:   func() string { return "更新已关联路径: " + d.sourceLabel.Get() },
		Body:        []core.Node{d.bodyView()},
		Footer:      footer,
	})
	removal := core.Dynamic(func(cx *core.Scope) core.Node {
		return shared.ConfirmDialog(shared.ConfirmProps{
			Open: func() bool { return d.removalOpen.Get() },
			OnOpenChange: func(open bool) {
				if !open {
					d.closeRemovalConfirm()
				}
			},
			TestID:       "source-associated-removal-confirm",
			Eyebrow:      "移除确认",
			Title:        d.removalTitle(),
			Description:  d.removalDescription(),
			ConfirmLabel: "移除",
			Danger:       true,
			Loading:      func() bool { return d.removing.Get() },
			Error:        func() string { return d.removalErr.Get() },
			OnConfirm:    d.confirmRemoval,
		})
	})
	return core.Group{dialog, removal}
}

func (d *sourceAssociatedDialog) bodyView() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		loading := d.loading.Get()
		pulling := d.pulling.Get()
		updatePreview := d.updatePreview.Get()
		removePreview := d.removePreview.Get()
		if d.pullWithoutContent() || (loading && updatePreview == nil && removePreview == nil) {
			text := "正在读取已关联路径..."
			if pulling {
				text = "正在首次拉取来源内容..."
				if d.forcePulling.Get() {
					text = "正在强制拉取来源内容..."
				}
			}
			return centeredArea("source-associated-placeholder",
				shared.Muted(text),
				core.Show{When: func() bool { return d.pulling.Get() }, Then: func(*core.Scope) core.Node {
					return ui.Button{Text: "取消拉取", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: d.cancelFetch}
				}},
			)
		}
		if d.cancelled.Get() {
			return centeredArea("source-associated-cancelled",
				shared.Muted("已取消拉取，未执行更新。"),
				ui.Button{Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "source-associated-retry", OnPress: func() { d.loadPreviews("auto", false) }},
			)
		}
		if errMessage := d.err.Get(); errMessage != "" {
			return centeredArea("source-associated-error",
				core.Text{Content: errMessage, Style: ui.TypeBody, StyleFunc: ui.Colored(c.Danger)},
				ui.Button{Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "source-associated-retry", OnPress: func() { d.loadPreviews("auto", false) }},
			)
		}
		if updatePreview == nil && removePreview == nil {
			return core.Group(nil)
		}
		children := []core.Node{}
		if notice := d.pullNotice(); notice != "" {
			children = append(children, shared.Muted(notice))
		}
		if stale := d.staleNotice(); stale != "" {
			children = append(children, shared.Muted(stale))
		}
		rows := d.rows()
		skippedCount := 0
		for _, row := range rows {
			if row.Skipped {
				skippedCount++
			}
		}
		if d.degraded() {
			children = append(children, core.View{TestID: "source-associated-degraded", Children: []core.Node{
				core.Text{Content: "无法发现来源内容：" + d.degradedReason.Get() + " 已降级为仅可移除，更新动作不可用。", Style: ui.TypeBody, StyleFunc: ui.Colored(c.Danger)},
			}})
		} else {
			summary := d.summary()
			children = append(children, shared.Muted("按来源的匹配规则收敛已关联路径：新增 "+itoa(summary.Add)+"、净移除 "+itoa(summary.Remove)+"、刷新 "+itoa(summary.Refresh)+"。冲突路径整条跳过，其余路径仍会更新。"))
			if skippedCount > 0 {
				children = append(children, shared.Muted("跳过的路径不会被覆盖；请到对应技能路径的「管理技能」里处理冲突。"))
			}
		}
		if len(rows) == 0 {
			children = append(children, shared.Muted("这个来源还没有已关联路径。请到对应技能路径的「管理技能」里添加。"))
		} else {
			links, pathCount := d.removableStats()
			applicableCount := 0
			for _, row := range rows {
				if !row.Skipped && row.Counts != nil {
					applicableCount++
				}
			}
			headerSummary := "将更新 " + itoa(applicableCount) + " 条，跳过 " + itoa(skippedCount) + " 条"
			if d.degraded() {
				headerSummary = "将移除 " + itoa(links) + " 个链接，涉及 " + itoa(pathCount) + " 条路径"
			}
			children = append(children, withTestID("source-associated-rows-header", shared.Wrap(
				core.Text{Content: "关联路径 " + itoa(len(rows)) + " 条", Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text)},
				shared.Muted(headerSummary),
			)))
			rowNodes := make([]core.Node, 0, len(rows))
			for _, snapshotRow := range rows {
				row := snapshotRow
				rowNodes = append(rowNodes, d.rowView(row))
			}
			children = append(children, shared.StackGap(10, rowNodes...))
		}
		if warnings := d.warnings(); len(warnings) > 0 {
			warningNodes := []core.Node{core.Text{Content: "警告", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)}}
			for _, warning := range warnings {
				text := warning
				warningNodes = append(warningNodes, shared.Muted(text))
			}
			children = append(children, withTestID("source-associated-warnings", shared.StackGap(4, warningNodes...)))
		}
		if refreshErr := d.refreshError.Get(); refreshErr != "" {
			children = append(children, withTestID("source-associated-refresh-error", shared.StackGap(4,
				core.Text{Content: "提示", Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Muted)},
				shared.Muted(refreshErr),
			)))
		}
		return shared.StackGap(10, children...)
	})
}

func (d *sourceAssociatedDialog) rowView(row assocRow) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		c := ui.ColorsOf(cx)
		expanded := d.isExpanded(row.PathID)
		meta := ""
		if row.Outcome != nil && row.Outcome.Tone == "success" {
			meta = row.Outcome.Text
		} else if row.Counts != nil {
			meta = "新增 " + itoa(row.Counts.Add) + " · 净移除 " + itoa(row.Counts.Remove) + " · 刷新 " + itoa(row.Counts.Refresh)
		} else {
			meta = "移除 " + itoa(len(row.RemoveLinks)) + " 个链接"
		}
		titleRowChildren := []core.Node{
			shared.Tooltip{Text: row.PathID, Trigger: core.Text{
				TestID:  "source-associated-row-title-" + row.PathID,
				Content: row.PathID, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
				Style: ui.TypeLabel, StyleFunc: ui.Colored(c.Text),
			}},
			core.Show{When: func() bool { return row.Outcome != nil }, Then: func(*core.Scope) core.Node {
				outcome := row.Outcome
				if outcome == nil {
					return core.Group(nil)
				}
				tone := shared.ToneSuccess
				if outcome.Tone == "failure" {
					tone = shared.ToneDanger
				}
				return core.View{TestID: "source-associated-row-outcome", Label: outcome.Label + "：" + outcome.Text, Children: []core.Node{
					shared.RowGap(4, shared.Badge(outcome.Label, tone)),
				}}
			}},
			core.Show{When: func() bool { return row.Outcome == nil && row.Skipped }, Then: func(*core.Scope) core.Node {
				return shared.Badge(row.StatusLabel, shared.ToneDanger)
			}},
		}
		headerButtonChildren := []core.Node{
			fillStack(0, shared.Row(
				ui.IconOf(func() *core.SVG {
					if d.isExpanded(row.PathID) {
						return lucide.ChevronDown()
					}
					return lucide.ChevronRight()
				}, 14, c.Muted),
				fillStack(2,
					shared.Wrap(titleRowChildren...),
					truncatedCodeLine(row.Dir, c.Muted),
					shared.Muted(meta),
				),
			)),
		}
		if row.Outcome != nil && row.Outcome.Tone == "failure" {
			headerButtonChildren = append(headerButtonChildren, core.Text{TestID: "source-associated-row-failure", Content: row.Outcome.Text, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)})
		}
		headerButton := core.View{
			TestID: "source-associated-row-" + row.PathID,
			Role:   core.RoleButton, Label: row.PathID,
			Expanded:      func() bool { return d.isExpanded(row.PathID) },
			ShowsExpanded: true,
			OnPress:       func(core.PressEvent) { d.toggleRow(row.PathID) },
			Style:         core.Style{Gap: 4, FlexGrow: 1, MinWidth: core.Pt(0), Padding: core.Symmetric(4, 4)},
			StyleFunc:     pressableStateStyle(cx),
			Children:      headerButtonChildren,
		}
		header := startRow(8,
			headerButton,
			ui.Button{
				Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
				TestID: "source-associated-row-remove-" + row.PathID,
				Disabled: func() bool {
					return d.dialogBusy() || d.removalOpen.Get() || row.Skipped || len(row.RemoveLinks) == 0
				},
				OnPress: func() { d.askRemovePath(row) },
			},
		)
		children := []core.Node{header}
		if expanded {
			contentMap := d.rowContent.Get()
			content, ok := contentMap[row.PathID]
			bodyChildren := []core.Node{}
			switch {
			case ok && content.Loading:
				bodyChildren = append(bodyChildren, shared.Muted("正在读取路径内容..."))
			case ok && content.Error != "":
				bodyChildren = append(bodyChildren, withTestID("source-associated-row-content-error", shared.Row(
					core.Text{Content: content.Error, Style: ui.TypeCaption, StyleFunc: ui.Colored(c.Danger)},
					ui.Button{Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, TestID: "source-associated-row-content-retry", OnPress: func() { d.ensureRowContent(row.PathID) }},
				)))
			case ok && content.Loaded:
				if len(content.Links) == 0 {
					bodyChildren = append(bodyChildren, shared.Muted("这个路径还没有该来源的技能。"))
				} else {
					linkNodes := make([]core.Node, 0, len(content.Links))
					for _, snapshotLink := range content.Links {
						link := snapshotLink
						info := skillLinkStateLabel(link.State)
						linkNodes = append(linkNodes, withTestID("source-associated-row-link", shared.Row(
							shared.Tooltip{Text: link.SkillName, Trigger: core.Text{
								Content: link.SkillName, MaxLines: 1, EllipsizeMode: core.EllipsizeTail,
								Style:     ui.TypeLabel.Merge(core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}),
								StyleFunc: ui.Colored(c.Text),
							}},
							shared.Badge(info.Label, shared.ToneNeutral),
							fillStack(0, truncatedCodeLine(link.SourcePath, c.Muted)),
							ui.Button{
								Text: "移除", Variant: ui.ButtonDanger, Size: ui.SizeSmall,
								TestID: "source-associated-link-remove-" + link.SkillName,
								Disabled: func() bool {
									return d.dialogBusy() || d.removalOpen.Get() || row.Skipped
								},
								OnPress: func() { d.askRemoveSkill(row.PathID, link) },
							},
						)))
					}
					bodyChildren = append(bodyChildren, shared.StackGap(6, linkNodes...))
				}
			}
			children = append(children, core.View{
				TestID:   "source-associated-row-body",
				Style:    core.Style{Gap: 4, Padding: core.Edges{Left: disclosureBodyIndent, Top: 4, Bottom: 2}, MinWidth: core.Pt(0)},
				Children: bodyChildren,
			})
		}
		return shared.FlatCard(children, "source-associated-row-card")
	})
}
