package providers

import (
	"maps"

	"github.com/nsgo-dev/nsgo/core"

	domain "reins/internal/providers"
)

// listRowTitleIndent is the offset from a ui.ListRow's leading edge to its
// title text: ListRow padding 8 + leading slot 18 + line gap 8. Expanded
// content below a ListRow indents by the same amount so fields and tables
// align under the row title instead of the chevron.
const listRowTitleIndent core.Points = 34

// ---------------------------------------------------------------------------
// 编辑提供商表单
// ---------------------------------------------------------------------------

func (w *pane) updateEditForm(fn func(*ProviderFormState)) {
	current := w.editForm.GetUntracked()
	if current == nil {
		return
	}
	next := current.clone()
	fn(&next)
	w.editForm.Set(&next)
}

func (w *pane) setProviderIDInput(value string) {
	normalized := normalizeProviderIdInput(value)
	w.updateEditForm(func(f *ProviderFormState) {
		f.ProviderID = normalized
		f.Errors.ProviderID = ""
	})
}

func (w *pane) setProviderLabelInput(value string) {
	w.updateEditForm(func(f *ProviderFormState) {
		f.Label = value
		f.Errors.Label = ""
	})
}

func (w *pane) setProviderProtocolInput(value domain.ProviderProtocol) {
	w.updateEditForm(func(f *ProviderFormState) { f.Protocol = value })
}

func (w *pane) setProviderBaseURLInput(value string) {
	w.updateEditForm(func(f *ProviderFormState) {
		f.BaseURL = value
		f.Errors.BaseURL = ""
	})
}

func (w *pane) setProviderAPIKeyInput(value string) {
	w.updateEditForm(func(f *ProviderFormState) { f.APIKey = value })
}

func findModelRow(models []ProviderModelForm, rowKey string) *ProviderModelForm {
	for i := range models {
		if models[i].RowKey == rowKey {
			copyRow := models[i]
			return &copyRow
		}
	}
	return nil
}

func (w *pane) updateModelRow(rowKey string, fn func(*ProviderModelForm)) {
	w.updateEditForm(func(f *ProviderFormState) {
		for i := range f.Models {
			if f.Models[i].RowKey != rowKey {
				continue
			}
			f.Models[i] = f.Models[i].clone()
			fn(&f.Models[i])
			break
		}
		if len(f.Models) > 0 {
			f.Errors.Models = ""
		}
	})
}

func (w *pane) addModelRows(rows []ProviderModelForm) {
	w.updateEditForm(func(f *ProviderFormState) {
		for _, row := range rows {
			f.Models = append(f.Models, row.clone())
		}
		if len(f.Models) > 0 {
			f.Errors.Models = ""
		}
	})
}

func (w *pane) toggleModelRowExpanded(rowKey string) {
	current := w.editExpanded.GetUntracked()
	next := make(map[string]bool, len(current)+1)
	maps.Copy(next, current)
	next[rowKey] = !next[rowKey]
	w.editExpanded.Set(next)
}

func (w *pane) isModelRowExpanded(rowKey string) bool {
	return w.editExpanded.Get()[rowKey]
}

func (w *pane) removeModelRow(rowKey string) {
	if w.modelsDevOpen.GetUntracked() && w.modelsDevTargetKey.GetUntracked() == rowKey {
		w.closeModelsDevDialog()
	}
	w.updateEditForm(func(f *ProviderFormState) {
		next := make([]ProviderModelForm, 0, len(f.Models))
		for _, row := range f.Models {
			if row.RowKey != rowKey {
				next = append(next, row)
			}
		}
		f.Models = next
		if len(f.Models) > 0 {
			f.Errors.Models = ""
		}
	})
}

func (w *pane) editFormExistingIDs() []string {
	form := w.editForm.GetUntracked()
	if form == nil {
		return []string{}
	}
	out := make([]string, 0, len(form.Models))
	for _, model := range form.Models {
		out = append(out, model.ID)
	}
	return out
}
