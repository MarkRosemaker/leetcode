# Architecture

The module holds one package per problem, in a folder named
`<number>-<slug>` after LeetCode's number and slug. The package's name is the
slug without hyphens, prefixed with `p` where it would start with a digit.
The solution is `<slug>.go` and its test `<slug>_test.go`; a few folders keep
the file names they were written with, and a folder may hold the images the
problem's text shows.

The code is laid out as `leet new` writes it, which passes the golangci-lint
configuration devtool generates: a package comment naming the problem, a doc
comment that opens with a one-line summary, links the problem, holds its text
and ends with a period, and a comment on every exported name. A design
problem's doc comment is on its type, so its summary starts with the type's
name.

A solution is solved once nothing in it panics with `"not solved"`, the
marker `leet new` writes into a stub. `leet readme` reads the folders and
writes `README/tail.md`: the solved problems with their title and difficulty
from the leetcode-catalog that `leet` embeds, and the first line of each
solution's doc comment.

- `contests/<contest>/` holds a contest's ranking and the links to its
  problems; `contests/<slug>/` a contest problem without a number yet, until
  `leet adopt` moves it under its number.
- `cracking/` holds packages of their own, not tied to a problem.
- `lists/<name>.txt` holds a problem list, one number per line.

Trees and lists are `binarytree.Node[int]` and `linkedlist.Node[int]` from
leetcode-ds, under LeetCode's names `TreeNode` and `ListNode`. Tests write
them in LeetCode's notation, as in `binarytree.MustParse[int]("[1,null,2]")`.
