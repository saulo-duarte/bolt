package gopherrouter

import "strings"

type node struct {
	path     string
	part     string
	children []*node
	isWild   bool
	handlers map[string][]HandlerFunc
}

func (n *node) insert(path string, parts []string, method string, handlers []HandlerFunc) {
	if len(parts) == 0 {
		n.path = path
		if n.handlers == nil {
			n.handlers = make(map[string][]HandlerFunc)
		}
		n.handlers[method] = handlers
		return
	}

	part := parts[0]
	child := n.matchChild(part)

	if child == nil {
		child = &node{
			part:   part,
			isWild: part[0] == ':' || part[0] == '*',
		}
		n.children = append(n.children, child)
	}

	child.insert(path, parts[1:], method, handlers)
}

func (n *node) matchChild(part string) *node {
	for _, child := range n.children {
		if child.part == part || child.isWild {
			return child
		}
	}
	return nil
}

func (n *node) search(parts []string, params Params) (*node, Params) {
	if len(parts) == 0 || strings.HasPrefix(n.part, "*") {
		if n.handlers == nil {
			return nil, nil
		}

		if strings.HasPrefix(n.part, "*") {
			params = append(params, Param{
				Key:   n.part[1:],
				Value: strings.Join(parts, "/"),
			})
		}
		return n, params
	}

	part := parts[0]
	children := n.matchChildren(part)

	for _, child := range children {
		newParams := params
		if child.isWild && child.part[0] == ':' {
			newParams = append(newParams, Param{
				Key:   child.part[1:],
				Value: part,
			})
		}

		result, finalParams := child.search(parts[1:], newParams)
		if result != nil {
			return result, finalParams
		}
	}

	return nil, nil
}

func (n *node) matchChildren(part string) []*node {
	nodes := make([]*node, 0)
	for _, child := range n.children {
		if child.part == part || child.isWild {
			nodes = append(nodes, child)
		}
	}
	return nodes
}
