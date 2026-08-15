package graph

type Node struct {
	Hash    string
	Parents []string
}

type DAG struct {
	nodes map[string]*Node
}

func NewDAG() *DAG {
	return &DAG{
		nodes: make(map[string]*Node),
	}
}

func (d *DAG) AddNode(hash string, parents []string) {
	d.nodes[hash] = &Node{
		Hash:    hash,
		Parents: parents,
	}
}

func (d *DAG) GetNode(hash string) (*Node, bool) {
	node, exists := d.nodes[hash]
	return node, exists
}

func (d *DAG) HasNode(hash string) bool {
	_, exists := d.nodes[hash]
	return exists
}

func (d *DAG) GetAllNodes() []*Node {
	nodes := make([]*Node, 0, len(d.nodes))
	for _, node := range d.nodes {
		nodes = append(nodes, node)
	}
	return nodes
}

func (d *DAG) GetParents(hash string) []string {
	if node, exists := d.nodes[hash]; exists {
		return node.Parents
	}
	return nil
}

func (d *DAG) GetChildren(hash string) []string {
	var children []string
	for _, node := range d.nodes {
		for _, parent := range node.Parents {
			if parent == hash {
				children = append(children, node.Hash)
				break
			}
		}
	}
	return children
}

func (d *DAG) Size() int {
	return len(d.nodes)
}
