// This file provides functions for sorting colors.

package colorful

import "math"

// A colorEdge always stores the smaller input index first.
type colorEdge struct {
	u, v     int
	distance float64
}

// Break ties by the original indices so that equal distances still give a
// unique minimum spanning tree.
func (e colorEdge) less(other colorEdge) bool {
	if e.distance != other.distance {
		return e.distance < other.distance
	}
	if e.u != other.u {
		return e.u < other.u
	}
	return e.v < other.v
}

// minSpanTree uses Prim's algorithm to build a tree rooted at root.
// For each color outside the tree we only need its cheapest edge into the
// tree, so we can consider each pair once using linear space.
func minSpanTree(cs []Color, root int) [][]int {
	inTree := make([]bool, len(cs))
	best := make([]colorEdge, len(cs))
	parent := make([]int, len(cs))

	u := root
	for count := 1; count < len(cs); count++ {
		inTree[u] = true
		next := -1
		for v := range cs {
			if inTree[v] {
				continue
			}

			// Evaluate distances in input order, regardless of which endpoint
			// joined the tree first.
			i, j := u, v
			if i > j {
				i, j = j, i
			}
			edge := colorEdge{i, j, cs[i].DistanceCIEDE2000(cs[j])}
			if count == 1 || edge.less(best[v]) {
				best[v] = edge
				parent[v] = u
			}
			if next == -1 || best[v].less(best[next]) {
				next = v
			}
		}
		u = next
	}

	// Collect children in input order for the prefix traversal.
	children := make([][]int, len(cs))
	for v, p := range parent {
		if v != root {
			children[p] = append(children[p], v)
		}
	}
	return children
}

// Sorted sorts a list of Color values.  Sorting is not a well-defined operation
// for colors so the intention here primarily is to order colors so that the
// transition from one to the next is fairly smooth. It returns a new slice and
// leaves cs unchanged.
func Sorted(cs []Color) []Color {
	// Do nothing in trivial cases.
	newCs := make([]Color, 0, len(cs))
	if len(cs) < 2 {
		return append(newCs, cs...)
	}

	// Find the darkest color in the list.
	var black Color
	var dIdx int             // Index of darkest color
	light := math.MaxFloat64 // Lightness of darkest color (distance from black)
	for i, c := range cs {
		d := black.DistanceCIEDE2000(c)
		if d < light {
			dIdx = i
			light = d
		}
	}

	// Traverse the tree starting from the darkest color.
	children := minSpanTree(cs, dIdx)
	var walkFrom func(int)
	walkFrom = func(u int) {
		newCs = append(newCs, cs[u])
		for _, v := range children[u] {
			walkFrom(v)
		}
	}
	walkFrom(dIdx)
	return newCs
}
