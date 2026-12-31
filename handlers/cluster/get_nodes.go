package cluster

import (
	"net/http"

	"github.com/judgenot0/judge-backend/utils"
)

func (h *Handler) getNodes(w http.ResponseWriter, r *http.Request) {
	// Nodes are only ever appended, so the slice read here stays valid after the unlock.
	h.mu.RLock()
	nodes := h.nodes
	h.mu.RUnlock()

	utils.SendResponse(w, 200, "Nodes retrieved successfully", nodes)
}
