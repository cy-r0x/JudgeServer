package cluster

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/judgenot0/judge-backend/utils"
)

func (h *Handler) registerNode(w http.ResponseWriter, r *http.Request) {
	// Implementation for registering a node in the cluster
	decoder := json.NewDecoder(r.Body)
	var node Node
	if err := decoder.Decode(&node); err != nil {
		utils.SendResponse(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if len(node.Targets) == 0 || node.Targets[0] == "" {
		utils.SendResponse(w, http.StatusBadRequest, "A target is required", nil)
		return
	}

	node.Labels = map[string]string{"node": h.addNode(node)}
	utils.SendResponse(w, 200, "Node registered successfully", node)
}

// addNode stores the node and returns its name. A node that registers again keeps its name.
func (h *Handler) addNode(node Node) string {
	h.mu.Lock()
	defer h.mu.Unlock()

	if name, exist := h.availableNodes[node.Targets[0]]; exist {
		return name
	}

	name := "node_" + strconv.Itoa(len(h.nodes)+1)
	node.Labels = map[string]string{"node": name}
	h.nodes = append(h.nodes, node)
	h.availableNodes[node.Targets[0]] = name
	return name
}
