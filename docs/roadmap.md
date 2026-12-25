# Roadmap

## The zigzag of problem 6

LeetCode's drawing has `I I` in a row, which lint's `dupword` takes for a mistake and
its `--fix` cut. A `//nolint:dupword` in the package comment keeps it, but `leet
refresh` writes that comment anew without it, and the next `make ready` cuts the
drawing again. leet is to keep the line, or write it itself.

## Lint that does not end

`make ready` does not get past `golangci-lint` within ten minutes, with every core
busy. The linter `wastedassign` copies a block of code once for each instruction in it,
and six tests hold inputs of up to 1.2 MB as Go literals, each one block: those of
problems 11, 15, 128, 215, 287 and 1452. Without that linter, all of lint takes six
seconds. The inputs could move into files under `testdata/`, or devtool's lint
configuration do without `wastedassign`. Excluding test files from it saves no time:
golangci-lint runs it on them all the same, and only hides what it finds.

## Images nobody names

About 50 folders hold the images of the problem's examples, as `ex1.jpg` of problem
100, and neither the text nor the test names them. `leet new` names them in a comment
above each example's case, as `Image: ex1.jpg`; the tests here were written before.
