package shared

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func FieldError(message string, testID string) core.Node {
	if message == "" {
		return core.Group(nil)
	}
	return core.Text{TestID: testID, Role: core.RoleAlert, Content: message, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger})}
}

func FieldErrorFunc(message func() string, testID string) core.Node {
	if message == nil {
		return core.Group(nil)
	}
	return core.Show{
		When: func() bool { return message() != "" },
		Then: func(*core.Scope) core.Node {
			return core.Text{TestID: testID, Role: core.RoleAlert, ContentFunc: message, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorDanger})}
		},
	}
}
