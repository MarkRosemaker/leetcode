package serializeanddeserializebinarytree

import (
	"math"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestSerializeAndDeserializeBinaryTree(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []string{
		"[1,2,3,null,null,4,5]",
		"[]",
		"[1,null,2]",
		"[1,2,3,null,null,4,5,6,7]",
		"[4,-7,-3,null,null,-9,-3,9,-7,-4,null,6,null,-6,-6,null,null,0,6,5,null,9,null,null,-1,-4,null,null,null,-2]",
		"[1,2,-13,null,null,4,5]",
		"[1]",
	} {
		ser := Constructor()
		deser := Constructor()
		root := binarytree.MustParse[int](tc)
		data := ser.serialize(root)

		if ans := deser.deserialize(data); !ans.Equal(root) {
			t.Fatalf("%v => %q => %v", root, data, ans)
		}
	}
}
