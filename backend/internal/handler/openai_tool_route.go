package handler

import "github.com/Wei-Shaw/sub2api/internal/service"

const toolRouteUnavailable = "Tool calls for this model require a Responses-capable account; none is available in this group"

// Exclude only for this request. This is not an upstream failure: do not
// penalize the account, consume a retry on it or write a partial response.
func skipChatOnlyToolAccount(route service.ToolRoute, selection *service.AccountSelectionResult, excluded map[int64]struct{}) bool {
	if selection == nil || !route.NeedsDifferentAccount(selection.Account) {
		return false
	}
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
		selection.ReleaseFunc = nil
	}
	excluded[selection.Account.ID] = struct{}{}
	return true
}
