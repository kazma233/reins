package workspace

import (
	"sort"

	domain "reins/internal/workspace"
)

type mcpCellStateIndex map[string]map[string]domain.McpPathStateInspection
type mcpCheckedCells map[string]map[string]bool

type mcpCellOutcome struct {
	Label  string
	Detail string
}

type mcpCellOutcomeMap map[string]mcpCellOutcome

func buildMcpCellStates(inspection *domain.WorkspaceInspection) mcpCellStateIndex {
	index := mcpCellStateIndex{}
	if inspection == nil {
		return index
	}
	for _, mcp := range inspection.Mcps {
		paths := map[string]domain.McpPathStateInspection{}
		for _, path := range mcp.Paths {
			paths[path.PathID] = path
		}
		index[mcp.Name] = paths
	}
	return index
}

func isCellSelectable(transport domain.McpTransport, sseUnsupported bool, pathItem *domain.McpPathStateInspection) bool {
	if pathItem != nil && pathItem.State == domain.PathStateError {
		return false
	}
	return !(transport == domain.TransportSSE && sseUnsupported)
}

func cellDisabledReason(transport domain.McpTransport, sseUnsupported bool, pathItem *domain.McpPathStateInspection) string {
	if pathItem != nil && pathItem.State == domain.PathStateError {
		if pathItem.Detail != "" {
			return pathItem.Detail
		}
		return "读取目标配置失败。"
	}
	if transport == domain.TransportSSE && sseUnsupported {
		return "该工具不接受 SSE transport 的 MCP。"
	}
	return ""
}

func defaultCheckedCells(servers []domain.McpConfigView, paths []domain.McpPathView, cellStates mcpCellStateIndex) mcpCheckedCells {
	checked := mcpCheckedCells{}
	for _, server := range servers {
		states := cellStates[server.Name]
		for _, path := range paths {
			state, ok := states[path.Name]
			if !ok || state.State != domain.PathStatePresent {
				continue
			}
			stateCopy := state
			if !isCellSelectable(server.Transport, path.SSEUnsupported, &stateCopy) {
				continue
			}
			row := checked[server.Name]
			if row == nil {
				row = map[string]bool{}
				checked[server.Name] = row
			}
			row[path.Name] = true
		}
	}
	return checked
}

func cloneChecked(checked mcpCheckedCells) mcpCheckedCells {
	next := mcpCheckedCells{}
	for name, paths := range checked {
		copied := map[string]bool{}
		for path, value := range paths {
			copied[path] = value
		}
		next[name] = copied
	}
	return next
}

func isCellChecked(checked mcpCheckedCells, serverName, pathID string) bool {
	row := checked[serverName]
	return row != nil && row[pathID]
}

func toggleCell(checked mcpCheckedCells, serverName, pathID string) mcpCheckedCells {
	next := cloneChecked(checked)
	if next[serverName] == nil {
		next[serverName] = map[string]bool{}
	}
	next[serverName][pathID] = !next[serverName][pathID]
	return next
}

func setCellsChecked(checked mcpCheckedCells, serverNames, pathIDs []string, selected bool) mcpCheckedCells {
	next := cloneChecked(checked)
	for _, serverName := range serverNames {
		if next[serverName] == nil {
			next[serverName] = map[string]bool{}
		}
		for _, pathID := range pathIDs {
			if selected {
				next[serverName][pathID] = true
			} else {
				delete(next[serverName], pathID)
			}
		}
	}
	return next
}

func collectCheckedCells(checked mcpCheckedCells) []domain.McpSyncCell {
	serverNames := make([]string, 0, len(checked))
	for name := range checked {
		serverNames = append(serverNames, name)
	}
	sort.Strings(serverNames)
	cells := make([]domain.McpSyncCell, 0)
	for _, serverName := range serverNames {
		row := checked[serverName]
		pathIDs := make([]string, 0, len(row))
		for pathID, on := range row {
			if on {
				pathIDs = append(pathIDs, pathID)
			}
		}
		sort.Strings(pathIDs)
		for _, pathID := range pathIDs {
			cells = append(cells, domain.McpSyncCell{ServerName: serverName, PathID: pathID})
		}
	}
	return cells
}

func excludeCells(cells []domain.McpSyncCell, excluded []domain.McpSyncCell) []domain.McpSyncCell {
	dropped := map[string]bool{}
	for _, cell := range excluded {
		dropped[cell.ServerName+"\n"+cell.PathID] = true
	}
	out := make([]domain.McpSyncCell, 0, len(cells))
	for _, cell := range cells {
		if !dropped[cell.ServerName+"\n"+cell.PathID] {
			out = append(out, cell)
		}
	}
	return out
}

func countCheckedCells(checked mcpCheckedCells) int {
	count := 0
	for _, row := range checked {
		for _, on := range row {
			if on {
				count++
			}
		}
	}
	return count
}

func mcpCellKey(serverName, pathID string) string {
	return serverName + "\x00" + pathID
}

func buildMcpFailureOutcomes(failed []domain.McpSyncItem, failedCreates []domain.McpSyncPreviewItem) mcpCellOutcomeMap {
	outcomes := mcpCellOutcomeMap{}
	for _, item := range failedCreates {
		detail := item.Detail
		if detail == "" {
			detail = "条目构造失败，未执行。"
		}
		outcomes[mcpCellKey(item.ServerName, item.PathID)] = mcpCellOutcome{Label: "无法写入", Detail: detail}
	}
	for _, item := range failed {
		detail := item.Detail
		if detail == "" {
			detail = "同步失败。"
		}
		outcomes[mcpCellKey(item.ServerName, item.PathID)] = mcpCellOutcome{Label: "同步失败", Detail: detail}
	}
	return outcomes
}

type mcpMatrix struct {
	Servers []domain.McpConfigView
	Paths   []domain.McpPathView
	States  mcpCellStateIndex
}

func newMcpMatrix(doc *domain.WorkspaceConfigDocument, inspection *domain.WorkspaceInspection) mcpMatrix {
	var servers []domain.McpConfigView
	var paths []domain.McpPathView
	if doc != nil && doc.Config != nil {
		servers = append(servers, doc.Config.Mcps...)
		paths = append(paths, doc.Config.McpPaths...)
	}
	return mcpMatrix{Servers: servers, Paths: paths, States: buildMcpCellStates(inspection)}
}

func (m mcpMatrix) path(pathID string) *domain.McpPathView {
	for i := range m.Paths {
		if m.Paths[i].Name == pathID {
			return &m.Paths[i]
		}
	}
	return nil
}

func (m mcpMatrix) server(name string) *domain.McpConfigView {
	for i := range m.Servers {
		if m.Servers[i].Name == name {
			return &m.Servers[i]
		}
	}
	return nil
}

func (m mcpMatrix) cellState(serverName, pathID string) *domain.McpPathStateInspection {
	row := m.States[serverName]
	if row == nil {
		return nil
	}
	state, ok := row[pathID]
	if !ok {
		return nil
	}
	return &state
}

func (m mcpMatrix) selectable(serverName, pathID string) bool {
	server := m.server(serverName)
	path := m.path(pathID)
	if server == nil || path == nil {
		return false
	}
	return isCellSelectable(server.Transport, path.SSEUnsupported, m.cellState(serverName, pathID))
}

func (m mcpMatrix) selectablePathIDs(serverName string) []string {
	out := make([]string, 0, len(m.Paths))
	for _, path := range m.Paths {
		if m.selectable(serverName, path.Name) {
			out = append(out, path.Name)
		}
	}
	return out
}

func (m mcpMatrix) selectableServerNames(pathID string) []string {
	out := make([]string, 0, len(m.Servers))
	for _, server := range m.Servers {
		if m.selectable(server.Name, pathID) {
			out = append(out, server.Name)
		}
	}
	return out
}

func (m mcpMatrix) allSelectableCells() []domain.McpSyncCell {
	out := make([]domain.McpSyncCell, 0)
	for _, server := range m.Servers {
		for _, path := range m.Paths {
			if m.selectable(server.Name, path.Name) {
				out = append(out, domain.McpSyncCell{ServerName: server.Name, PathID: path.Name})
			}
		}
	}
	return out
}

func (m mcpMatrix) groupSelection(cells []domain.McpSyncCell, checked mcpCheckedCells) (checkedAll, some bool, has bool) {
	if len(cells) == 0 {
		return false, false, false
	}
	has = true
	selected := 0
	for _, cell := range cells {
		if isCellChecked(checked, cell.ServerName, cell.PathID) {
			selected++
		}
	}
	return selected == len(cells), selected > 0 && selected < len(cells), true
}

func setCellsToggle(checked mcpCheckedCells, cells []domain.McpSyncCell) mcpCheckedCells {
	allChecked, _, has := mcpMatrix{}.groupSelection(cells, checked)
	if !has {
		return cloneChecked(checked)
	}
	next := cloneChecked(checked)
	for _, cell := range cells {
		if next[cell.ServerName] == nil {
			next[cell.ServerName] = map[string]bool{}
		}
		if allChecked {
			delete(next[cell.ServerName], cell.PathID)
		} else {
			next[cell.ServerName][cell.PathID] = true
		}
	}
	return next
}

func (m mcpMatrix) pruneChecked(checked mcpCheckedCells) mcpCheckedCells {
	next := mcpCheckedCells{}
	for _, server := range m.Servers {
		for _, path := range m.Paths {
			if !m.selectable(server.Name, path.Name) {
				continue
			}
			if isCellChecked(checked, server.Name, path.Name) {
				if next[server.Name] == nil {
					next[server.Name] = map[string]bool{}
				}
				next[server.Name][path.Name] = true
			}
		}
	}
	return next
}

func (m mcpMatrix) isGroupChecked(cells []domain.McpSyncCell, checked mcpCheckedCells) bool {
	all, _, has := m.groupSelection(cells, checked)
	return has && all
}

func (m mcpMatrix) isGroupIndeterminate(cells []domain.McpSyncCell, checked mcpCheckedCells) bool {
	_, some, has := m.groupSelection(cells, checked)
	return has && some
}
