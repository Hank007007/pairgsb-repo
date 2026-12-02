package yaml

import "fmt"

// Parse parses a single YAML document. Anchors are resolved before Parse
// returns; an alias whose anchor is not defined is an error.
func Parse(src string) (*Node, error) {
	s, err := newScanner(src)
	if err != nil {
		return nil, err
	}
	if s.eof() {
		return &Node{Kind: Document}, nil
	}
	root, err := s.parseNode(s.peek().indent)
	if err != nil {
		return nil, err
	}
	if !s.eof() {
		return nil, fmt.Errorf("line %d: unexpected content after document", s.peek().num)
	}
	doc := &Node{Kind: Document, Line: root.Line, Col: root.Col}
	doc.Items = []*Node{root}
	if err := resolveAnchors(root, map[string]*Node{}); err != nil {
		return nil, err
	}
	return doc, nil
}

func resolveAnchors(n *Node, anchors map[string]*Node) error {
	if n == nil {
		return nil
	}
	if n.Kind == Alias {
		if n.Value == "" {
			return fmt.Errorf("line %d: empty alias", n.Line)
		}
		target, ok := anchors[n.Value]
		if !ok {
			return fmt.Errorf("line %d: unknown anchor %q", n.Line, n.Value)
		}
		n.Alias = target
		return nil
	}
	if n.Anchor != "" {
		anchors[n.Anchor] = n
	}
	for i := range n.Pairs {
		if err := resolveAnchors(n.Pairs[i].Key, anchors); err != nil {
			return err
		}
		if err := resolveAnchors(n.Pairs[i].Value, anchors); err != nil {
			return err
		}
	}
	for _, item := range n.Items {
		if err := resolveAnchors(item, anchors); err != nil {
			return err
		}
	}
	return nil
}
