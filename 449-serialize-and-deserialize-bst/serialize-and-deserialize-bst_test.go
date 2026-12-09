package serializeanddeserializebst

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

func TestSerialize(t *testing.T) {
	t.Parallel()

	for _, tc := range []string{
		"[2,1,3]",
		"[]",
	} {
		ser := Constructor()
		deser := Constructor()
		root := binarytree.MustParse[int](tc)
		serialized := ser.serialize(root)

		if got := deser.deserialize(serialized); !got.Equal(binarytree.MustParse[int](tc)) {
			t.Fatalf("deserialize(serialize(%v)) = %v, serialization: %q", root, got, serialized)
		}
	}
}
