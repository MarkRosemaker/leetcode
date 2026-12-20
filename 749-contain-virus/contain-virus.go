// Package containvirus is LeetCode problem 749, Contain Virus.
//
// Return the number of walls used to quarantine a spreading virus, walling off the most threatening region each day.
//
// https://leetcode.com/problems/contain-virus/
//
// A virus is spreading rapidly, and your task is to quarantine the infected area by installing walls.
//
// The world is modeled as an m x n binary grid isInfected, where isInfected[i][j] == 0 represents uninfected cells, and isInfected[i][j] == 1 represents cells contaminated with the virus. A wall (and only one wall) can be installed between any two 4-directionally adjacent cells, on the shared boundary.
//
// Every night, the virus spreads to all neighboring cells in all four directions unless blocked by a wall. Resources are limited. Each day, you can install walls around only one region (i.e., the affected area (continuous block of infected cells) that threatens the most uninfected cells the following night). There will never be a tie.
//
// Return the number of walls used to quarantine all the infected regions. If the world will become fully infected, return the number of walls used.
//
// Constraints:
//
// - m == isInfected.length
// - n == isInfected[i].length
// - 1 <= m, n <= 50
// - isInfected[i][j] is either 0 or 1.
// - There is always a contiguous viral region throughout the described process that will infect strictly more uncontaminated squares in the next round.
package containvirus

// Cell represents a cell in the grid, with its row and column indices.
type Cell = [2]int

// Cells is a set of cells.
type Cells map[Cell]struct{}

func (cs Cells) set(r, c int) { cs[Cell{r, c}] = struct{}{} }

// World represents the grid world where the virus spreads,
// containing the infected cells and installed walls.
type World struct {
	m, n       int
	isInfected [][]int
	numWalls   int
}

// Region represents a region of infected cells,
// including the cells that are threatened by the infection and the walls needed to contain it.
type Region struct {
	// Cells that are infected in this region
	Infected Cells
	// Cells that are threatened by the infection in this region
	Threatened Cells
	// Number of walls needed to contain the infection in this region
	numWallsNeeded int
}

func (w *World) newRegion(visited [][]bool, rStart, cStart int) *Region {
	r := &Region{
		Infected:   Cells{},
		Threatened: Cells{},
	}

	r.addCell(w, visited, rStart, cStart)

	return r
}

// addCell adds an infected cell to the region.
func (reg *Region) addCell(w *World, visited [][]bool, r, c int) {
	if visited[r][c] { // already visited
		return
	}

	// Mark the cell as visited and add it to the region
	reg.Infected.set(r, c)
	visited[r][c] = true

	// Evluate adjacent cells
	for _, dir := range directions {
		rAdj, cAdj := r+dir[0], c+dir[1]
		if rAdj < 0 || cAdj < 0 || rAdj == w.m || cAdj == w.n {
			continue // invalid cell
		}

		switch w.isInfected[rAdj][cAdj] {
		case 1:
			// adjacent is also infected, recursively get threatened cells in the region
			reg.addCell(w, visited, rAdj, cAdj)
		case 0:
			// If adjacent is uninfected, then it is threatened
			// and a wall is required to prevent infection
			reg.Threatened.set(rAdj, cAdj)
			reg.numWallsNeeded++
		}
	}
}

// Regions represents a collection of regions in the world,
// each containing their threatened cells and the walls needed to contain them.
type Regions []*Region

func (rs Regions) getMostViral() *Region {
	if len(rs) == 0 {
		return nil
	}

	mostViral := rs[0]
	for _, region := range rs[1:] {
		if len(mostViral.Threatened) < len(region.Threatened) {
			mostViral = region
		}
	}

	return mostViral
}

func (w *World) getRegions() Regions {
	// Track visited cells to avoid duplicates
	visited := makeGrid[bool](w.m, w.n)

	regions := Regions{}
	for r := range w.m {
		for c := range w.n {
			if visited[r][c] || w.isInfected[r][c] < 1 {
				continue
			}

			// If the cell is infected and not visited, create a new region
			if region := w.newRegion(visited, r, c); len(region.Threatened) > 0 {
				regions = append(regions, region)
			}
		}
	}

	return regions
}

var directions = [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func containVirus(isInfected [][]int) int {
	// Approach: Simulate each round: flood-fill infected regions, wall off the one threatening the most cells, and let the others spread.
	// Initialize the world with the infected grid and an empty set of walls
	w := &World{
		m:          len(isInfected),
		n:          len(isInfected[0]),
		isInfected: isInfected,
	}

	for {
		// Calculate which cells are threatened for each region
		regions := w.getRegions()

		// Get the region that threatens the most uninfected cells
		mostViral := regions.getMostViral()

		// If no regions that threaten uninfected cells are found, we are done
		if mostViral == nil {
			break
		}

		// Install walls around the most viral region
		w.numWalls += mostViral.numWallsNeeded

		if len(regions) == 1 {
			// If there is only one region, it means we contained the last viral region
			break
		}

		// Mark the quarantined region as blocked
		for cell := range mostViral.Infected {
			w.isInfected[cell[0]][cell[1]] = -1
		}

		// Spread the virus to all threatened cells in non-quarantined regions
		for _, region := range regions {
			if region != mostViral {
				for cell := range region.Threatened {
					w.isInfected[cell[0]][cell[1]] = 1
				}
			}
		}
	}

	return w.numWalls
}

// ======= Helper Functions =======

// makeGrid creates a 2D grid of the specified size with the given type T.
func makeGrid[T any](m, n int) [][]T {
	grid := make([][]T, m)
	for r := range m {
		grid[r] = make([]T, n)
	}

	return grid
}
