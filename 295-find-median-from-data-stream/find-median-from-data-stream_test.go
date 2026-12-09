package findmedianfromdatastream

import "testing"

func TestFindMedian(t *testing.T) {
	t.Parallel()

	const null = 0
	for _, tc := range []struct {
		funcs []string
		input [][]int
		want  []float64
	}{
		// Explanation:
		// MedianFinder medianFinder = new MedianFinder();
		// medianFinder.addNum(1);    // arr = [1]
		// medianFinder.addNum(2);    // arr = [1, 2]
		// medianFinder.findMedian(); // return 1.5 (i.e., (1 + 2) / 2)
		// medianFinder.addNum(3);    // arr[1, 2, 3]
		// medianFinder.findMedian(); // return 2.0
		{
			[]string{"MedianFinder", "addNum", "addNum", "findMedian", "addNum", "findMedian"},
			[][]int{{}, {1}, {2}, {}, {3}, {}},
			[]float64{null, null, null, 1.5, null, 2.0},
		},
		{
			[]string{"MedianFinder", "addNum", "findMedian"},
			[][]int{{}, {1}, {}},
			[]float64{null, null, 1},
		},
		{
			[]string{"MedianFinder", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian"},
			[][]int{{}, {-1}, {}, {-2}, {}, {-3}, {}, {-4}, {}, {-5}, {}},
			[]float64{null, null, -1, null, -1.5, null, -2, null, -2.5, null, -3},
		},
		{
			[]string{"MedianFinder", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian"},
			[][]int{{}, {6}, {}, {10}, {}, {2}, {}, {6}, {}, {5}, {}, {0}, {}, {6}, {}, {3}, {}, {1}, {}, {0}, {}, {0}, {}},
			[]float64{null, null, 6.00000, null, 8.00000, null, 6.00000, null, 6.00000, null, 6.00000, null, 5.50000, null, 6.00000, null, 5.50000, null, 5.00000, null, 4.00000, null, 3.00000},
		},

		{
			[]string{"MedianFinder", "addNum", "addNum", "addNum", "addNum", "addNum", "addNum", "findMedian"},
			[][]int{{}, {1}, {3}, {2}, {1}, {2}, {3}, {}},
			[]float64{null, null, null, null, null, null, null, 2.0},
		},
	} {
		m := Constructor()

		for i, f := range tc.funcs[1:] {
			switch f {
			case "addNum":
				m.AddNum(tc.input[i+1][0])
			case "findMedian":
				if got := m.FindMedian(); got != tc.want[i+1] {
					t.Fatalf("m.FindMedian() = %v, want %v", got, tc.want[i+1])
				}
			}
		}
	}
}
