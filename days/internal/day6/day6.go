package day6

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/xelox/aoc2026/matrix"
)

type coords struct {
	X int
	Y int
}

func Solve(input string) (int, string) {
	targets := map[int]coords{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}
	return part1(input), part2(input, 2026, targets)
}

func (c coords) vector() matrix.Matrix { return matrix.Vector(c.X, c.Y) }

func part2(input string, rootId int, targets map[int]coords) string {
	initialNodes := parseInput(input)
	graph := fillGaps(initialNodes)
	// root := graph[rootId]
	targetIds := make([]int, 0, len(targets))
	for k := range targets {
		targetIds = append(targetIds, k)
	}
	// distances := bfs(graph, root, targetIds)
	localCoordinates := localCoordinatesGrid(graph, append(targetIds, rootId))
	rootLocal := localCoordinates[rootId]
	delete(localCoordinates, rootId)
	var knownLocals []coords
	var knownReals []coords
	for id, v := range targets {
		knownLocals = append(knownLocals, localCoordinates[id])
		knownReals = append(knownReals, v)
	}

	rootReal := locateTarget(rootLocal, knownLocals, knownReals)
	return fmt.Sprintf("%d,%d", rootReal.X, rootReal.Y)
}

func locateTarget(rootLocal coords, knownLocals, knownReals []coords) coords {
	/* Transformation:
	| X |   | a   b | | u |   | tx |
	|   | = |       | |   | + |    |
	| Y |   | c   d | | v |   | ty |
	        ~~~~M~~~~
	Where (X, Y) are the known real coordinates, (u, v) are the known local coordinates, (tx, ty) is the translation vector
	let's call a, b and c the vectors with real coordinates and a' b' and c' the vectors with the local coordinates, and t the translation vector
	Then:
	a' = M*a + t
	b' = M*b + t
	c' = M*c + t
	We can eliminate the translation with:
	b' - a' = M(b-a)
	c' - a' = M(c-a)
	The only unknown thus being the matrix M
	defining the displacement vectors:
	r1 = b - a
	r2 = c - a
	and
	l1 = b' - a'
	l2 = c' - a'
	Gives two equations:
	M(l1) = r1
	M(l2) = r2
	Then
	    | l1x l2x |   | r1x r2x |
	M * |         | = |         |
	    | l2y l2y |   | r1y r2y |
	Or
	ML = R
	then M = RL^-1
	*/
	if len(knownLocals) != 3 || len(knownReals) != 3 {
		panic("the number of knownLocals or knownReals is not 3")
	}

	La := knownLocals[0].vector()
	Lb := knownLocals[1].vector()
	Lc := knownLocals[2].vector()
	L1 := matrix.Sub(Lb, La)
	L2 := matrix.Sub(Lc, La)
	L := matrix.CombineVectors(L1, L2)

	Ra := knownReals[0].vector()
	Rb := knownReals[1].vector()
	Rc := knownReals[2].vector()
	R1 := matrix.Sub(Rb, Ra)
	R2 := matrix.Sub(Rc, Ra)
	R := matrix.CombineVectors(R1, R2)

	d := matrix.Det(L)
	if d == 0 {
		panic("the determinant is 0")
	}

	M := matrix.Mul(R, L.Adjugate()).Divide(d)
	t := matrix.Sub(Ra, matrix.Mul(M, La))
	v := matrix.Add(matrix.Mul(M, rootLocal.vector()), t)
	x, y := v.XY()
	return coords{X: x, Y: y}
}

func localCoordinatesGrid(graph map[int]*node, targets []int) map[int]coords {
	lastEdited := map[int]int{}
	currentDir := 0
	output := map[int]coords{}
	var currentNode *node
	for _, n := range graph {
		if len(n.neighbours) == 2 {
			currentNode = n
			break
		}
	}
	var x, y int = 0, 0
	i := 0
	for currentNode != nil {
		i += 1
		if slices.Contains(targets, currentNode.id) {
			output[currentNode.id] = coords{X: x, Y: y}
			if len(output) == len(targets) {
				return output
			}
		}
		if len(currentNode.neighbours) == 1 {
			currentDir += 1
			if currentDir > 3 {
				currentDir = 0
			}
		}
		var next *node
		for _, neighbor := range currentNode.neighbours {
			if next == nil {
				next = neighbor
			} else {
				if len(neighbor.neighbours) < len(next.neighbours) {
					next = neighbor
				} else if len(neighbor.neighbours) == len(next.neighbours) && lastEdited[neighbor.id] < lastEdited[next.id] {
					next = neighbor
				}
			}
		}
		if next == nil {
			break
		}
		for _, neighbor := range currentNode.neighbours {
			lastEdited[neighbor.id] = i
		}
		currentNode.drop()
		switch currentDir {
		case 0:
			x += 1
		case 1:
			y += 1
		case 2:
			x -= 1
		case 3:
			y -= 1
		}
		currentNode = next
	}
	return output
}

type bfsState int

const (
	undisovered bfsState = iota
	visited
	processed
)

func bfs(graph map[int]*node, root *node, targets []int) map[int]int {
	queue := []*node{root}
	states := map[int]bfsState{}
	parents := map[int]int{}
	for id := range graph {
		states[id] = undisovered
	}
	targetsFound := 0
search:
	for head := 0; head < len(queue); head += 1 {
		current := queue[head]
		for _, neighbor := range current.neighbours {
			if states[neighbor.id] == undisovered {
				states[neighbor.id] = visited
				parents[neighbor.id] = current.id
				if slices.Contains(targets, neighbor.id) {
					targetsFound += 1
					if targetsFound == len(targets) {
						break search
					}
				}
				queue = append(queue, neighbor)
			}
		}
	}
	var backTrace func(int, int) int
	backTrace = func(fromId int, distance int) int {
		if fromId == root.id {
			return distance
		}
		return backTrace(parents[fromId], distance+1)
	}
	output := map[int]int{}
	for _, t := range targets {
		output[t] = backTrace(t, 0)
	}
	return output
}

func part1(input string) int {
	initialNodes := parseInput(input)
	graph := fillGaps(initialNodes)
	return edgeScrap(graph)
}

func edgeScrap(graph map[int]*node) int {
	scrapQueue := []*node{}
	for _, current := range graph {
		if len(current.neighbours) < 4 {
			scrapQueue = append(scrapQueue, current)
		}
	}
	for head := 0; head < len(scrapQueue); head += 1 {
		current := scrapQueue[head]
		for _, neighbour := range current.neighbours {
			if len(neighbour.neighbours) == 4 {
				scrapQueue = append(scrapQueue, neighbour)
			}
			neighbour.removeNeighbour(current.id)
		}
		delete(graph, current.id)
		if len(graph) == 1 {
			for _, output := range graph {
				return output.id
			}
		}
	}
	return -1
}

type node struct {
	id         int
	neighbours []*node
}

type parseNode struct {
	id        int
	neighbour []int
}

func parseInput(input string) []parseNode {
	output := []parseNode{}
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		dashParts := strings.Split(strings.TrimSpace(line), "-")
		currentId, err := strconv.Atoi(dashParts[0])
		if err != nil {
			panic("Failed to parse string to int.")
		}
		neighboursStrings := strings.Split(dashParts[1], ",")
		neighbourNodes := []int{}
		for _, s := range neighboursStrings {
			id, err := strconv.Atoi(s)
			if err != nil {
				panic("Failed to parse string to int.")
			}
			neighbourNodes = append(neighbourNodes, id)
		}
		output = append(output, parseNode{id: currentId, neighbour: neighbourNodes})
	}
	return output
}

func fillGaps(nodes []parseNode) map[int]*node {
	output := map[int]*node{}
	// Create pointers
	for _, pn := range nodes {
		if _, exists := output[pn.id]; !exists {
			output[pn.id] = &node{id: pn.id, neighbours: []*node{}}
		}
		for _, pnn := range pn.neighbour {
			if _, exists := output[pnn]; !exists {
				output[pnn] = &node{id: pnn, neighbours: []*node{}}
			}
		}
	}
	// Make connections
	for _, pn := range nodes {
		current := output[pn.id]
		for _, pnn := range pn.neighbour {
			neighbour := output[pnn]
			current.complementNeighbours(neighbour)
			neighbour.complementNeighbours(current)
		}
	}
	return output
}

func (target *node) complementNeighbours(newNeighbour *node) {
	isNew := true
	for _, tn := range target.neighbours {
		if newNeighbour.id == tn.id {
			isNew = false
			break
		}
	}
	if isNew {
		target.neighbours = append(target.neighbours, newNeighbour)
	}
}

func (target *node) sprintf() string {
	output := fmt.Sprintf("{%d [", target.id)
	s := []string{}
	for _, n := range target.neighbours {
		s = append(s, fmt.Sprintf("%d", n.id))
	}
	output += strings.Join(s, " ")
	output += "]}"
	return output
}

func (target *node) removeNeighbour(id int) {
	for i, n := range target.neighbours {
		if n.id == id {
			target.neighbours[i] = target.neighbours[len(target.neighbours)-1]
			target.neighbours = target.neighbours[:len(target.neighbours)-1]
			return
		}
	}
}

func (target *node) drop() {
	for _, n := range target.neighbours {
		n.removeNeighbour(target.id)
	}
	target.neighbours = []*node{}
}
