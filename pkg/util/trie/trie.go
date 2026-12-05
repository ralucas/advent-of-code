package trie

import "github.com/ralucas/advent-of-code/pkg/util/set"

type mrt map[rune]*TrieNode

type Trie struct {
	root     *TrieNode
	depth    int
	maxDepth int
}

type TrieNode struct {
	Val      rune
	Children mrt
}

func newTrieNode(r rune) *TrieNode {
	return &TrieNode{Val: r, Children: make(map[rune]*TrieNode)}
}

func New(s string, maxDepth int) *Trie {
	t := &Trie{
		root:     &TrieNode{Children: make(map[rune]*TrieNode)},
		maxDepth: maxDepth,
	}

	t.Add(s)

	return t
}

func NewWithChildren(runes []rune, maxDepth int) *Trie {
	children := make(mrt)
	for _, r := range runes {
		children[r] = newTrieNode(r)
	}

	return &Trie{
		root:     &TrieNode{Children: children},
		depth:    1,
		maxDepth: maxDepth,
	}
}

func (t *Trie) Depth() int {
	return t.depth
}

func (t *Trie) Exists(s string) bool {
	children := t.root.Children

	for _, r := range s {
		_, exists := children[r]
		if !exists {
			return false
		}
		children = children[r].Children
	}

	return true
}

func (t *Trie) Add(s string) {
	t.depth = max(t.depth, len(s))

	children := t.root.Children

	for _, r := range s {
		_, ok := children[r]
		if !ok {
			children[r] = newTrieNode(r)
		}
		children = children[r].Children
	}
}

func values(m mrt) []*TrieNode {
	output := make([]*TrieNode, len(m))
	i := 0
	for _, v := range m {
		output[i] = v
		i += 1
	}

	return output
}

func (t *Trie) Append(r rune) {
	if t.depth == t.maxDepth {
		return
	}

	children := values(t.root.Children)

	i := 0
	for i < len(children) {
		child := children[i]
		if len(child.Children) == 0 {
			child.Children[r] = newTrieNode(r)
		} else {
			children = append(children, values(child.Children)...)
		}
		i += 1
	}

	t.depth += 1
}

func (t *Trie) AppendAll(rs []rune) {
	if t.depth == t.maxDepth {
		return
	}

	children := values(t.root.Children)

	i := 0
	for i < len(children) {
		child := children[i]
		if len(child.Children) == 0 {
			for _, r := range rs {
				child.Children[r] = newTrieNode(r)
			}
		} else {
			children = append(children, values(child.Children)...)
		}
		i += 1
	}

	t.depth += 1
}

func (t *Trie) StringsMinSize(n int) []string {
	result := set.New[string]()

	var collections [][]string

	for r, child := range t.root.Children {
		var coll []string
		collect(string(r), child.Children, &coll)
		collections = append(collections, coll)
	}

	for _, sa := range collections {
		for _, s := range sa {
			if len(s) >= n && len(s) < t.maxDepth {
				result.Add(s)
			}
		}
	}

	return result.Keys()
}

func collect(s string, next map[rune]*TrieNode, collector *[]string) {
	if len(next) == 0 {
		return
	}

	for r, child := range next {
		*collector = append(*collector, s+string(r))
		collect(s+string(r), child.Children, collector)
	}
}
