package db

type TreeNode struct {
	IsLeaf bool
	Keys   []uint64
}

type Tree struct {
	order int
	Root  PageID
}

func NewTree(order int) *Tree {
	return &Tree{
		order: order,
	}
}
