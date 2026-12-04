package domain

// SharedMemoryWriteTool names mutations to the global Alaya stores. Local-only
// sessions cannot write there until records carry enforceable locality labels.
func SharedMemoryWriteTool(name string) bool {
	switch name {
	case "memory_remember", "memory_revise", "knowledge_connect":
		return true
	default:
		return false
	}
}
