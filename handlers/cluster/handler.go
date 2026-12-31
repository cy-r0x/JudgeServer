package cluster

import "sync"

type Node struct {
	Targets []string          `json:"targets"`
	Labels  map[string]string `json:"labels,omitempty"`
}

type Handler struct {
	mu             sync.RWMutex // guards nodes and availableNodes
	nodes          []Node
	availableNodes map[string]string
}

func NewHandler() *Handler {
	return &Handler{
		nodes:          []Node{},
		availableNodes: make(map[string]string),
	}
}
