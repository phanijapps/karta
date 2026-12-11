package boot

// The chat plane's context policy (39): the same clearing the engine
// applies — one policy for both planes. The budget is the kit's (the one
// resolution chain), read per send; a model whose ceiling cannot be
// resolved clears nothing (the chat plane has no guard to refuse).

import "zbot/daemon/chat"

func wireChatContextPolicy(chatSvc *chat.Service, kit *engineKit) {
	chatSvc.SetContextPolicy(chat.ClearingPolicy())
	chatSvc.SetInputBudget(func(providerName, model string) int {
		if kit == nil || kit.budget == nil {
			return 0
		}
		n, err := kit.budget(providerName, model)
		if err != nil || n <= 0 {
			return 0
		}
		return n
	})
}
