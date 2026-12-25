---
tagline: LeetCode in Go, each solution beside its problem's text and tests.
---

My solutions to LeetCode problems, in Go. Each problem has a folder,
`<number>-<slug>`, with the solution and a table test of its examples. The
package comment holds my one-line summary, the problem's link and LeetCode's
full problem text; an `// Approach:` comment next to the code says
how it is solved. `go test ./...` runs every test.

The folders are scaffolded with `leet`, from
[leetcode-practice](https://github.com/MarkRosemaker/leetcode-practice), which
also writes the table below. Trees and lists come from
[leetcode-ds](https://github.com/MarkRosemaker/leetcode-ds). The problem texts
are LeetCode's and link to their pages on [leetcode.com](https://leetcode.com);
the license covers the code.

- [`lists/`](lists) holds problem lists, such as Blind 75, one number per line.
- [`contests/`](contests) holds my contest results, and the solutions of
  contest problems LeetCode has not numbered yet.
- [`cracking/`](cracking) holds implementations to practise: sorts, graphs,
  trees and dynamic programming.
