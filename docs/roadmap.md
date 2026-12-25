# Roadmap

## The zigzag of problem 6

LeetCode's drawing has `I I` in a row, which lint's `dupword` takes for a mistake and
its `--fix` cut. A `//nolint:dupword` in the package comment keeps it, but `leet
refresh` writes that comment anew without it, and the next `make ready` cuts the
drawing again. leet is to keep the line, or write it itself.

## Images nobody names

About 50 folders hold the images of the problem's examples, as `ex1.jpg` of problem
100, and neither the text nor the test names them. `leet new` names them in a comment
above each example's case, as `Image: ex1.jpg`; the tests here were written before.
