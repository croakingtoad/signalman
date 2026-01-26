// Package graph provides ASCII network graph visualization
package graph

import (
	"fmt"
	"math"
	"strings"

	"github.com/mattogodoy/nametag-tui/internal/models"
)

// Node represents a node in the graph
type Node struct {
	ID    string
	Label string
	X     float64
	Y     float64
}

// Edge represents an edge between two nodes
type Edge struct {
	From  string
	To    string
	Label string
}

// Graph represents a network graph
type Graph struct {
	Nodes  map[string]*Node
	Edges  []Edge
	Width  int
	Height int
}

// NewGraph creates a new graph
func NewGraph(width, height int) *Graph {
	return &Graph{
		Nodes:  make(map[string]*Node),
		Width:  width,
		Height: height,
	}
}

// AddNode adds a node to the graph
func (g *Graph) AddNode(id, label string) {
	g.Nodes[id] = &Node{
		ID:    id,
		Label: label,
	}
}

// AddEdge adds an edge between two nodes
func (g *Graph) AddEdge(from, to, label string) {
	g.Edges = append(g.Edges, Edge{
		From:  from,
		To:    to,
		Label: label,
	})
}

// BuildFromPeople builds a graph from people and their relationships
func (g *Graph) BuildFromPeople(people []models.Person, relationships []models.Relationship) {
	// Add nodes for all people
	for _, p := range people {
		g.AddNode(p.ID, p.DisplayName())
	}

	// Add edges for relationships
	for _, r := range relationships {
		label := ""
		if r.RelationshipType != nil {
			label = r.RelationshipType.Label
		}
		g.AddEdge(r.PersonID, r.RelatedPersonID, label)
	}

	// Calculate layout
	g.calculateLayout()
}

// calculateLayout calculates node positions using a simple force-directed layout
func (g *Graph) calculateLayout() {
	if len(g.Nodes) == 0 {
		return
	}

	// Initialize positions in a circle
	nodeCount := len(g.Nodes)
	centerX := float64(g.Width) / 2
	centerY := float64(g.Height) / 2
	radius := math.Min(centerX, centerY) * 0.7

	i := 0
	for _, node := range g.Nodes {
		angle := 2 * math.Pi * float64(i) / float64(nodeCount)
		node.X = centerX + radius*math.Cos(angle)
		node.Y = centerY + radius*math.Sin(angle)
		i++
	}

	// Run force-directed simulation (simplified)
	for iter := 0; iter < 50; iter++ {
		// Calculate repulsive forces between all nodes
		forces := make(map[string][2]float64)
		for id := range g.Nodes {
			forces[id] = [2]float64{0, 0}
		}

		for id1, n1 := range g.Nodes {
			for id2, n2 := range g.Nodes {
				if id1 >= id2 {
					continue
				}

				dx := n2.X - n1.X
				dy := n2.Y - n1.Y
				dist := math.Sqrt(dx*dx + dy*dy)
				if dist < 1 {
					dist = 1
				}

				// Repulsive force
				repulse := 500 / (dist * dist)
				fx := repulse * dx / dist
				fy := repulse * dy / dist

				forces[id1] = [2]float64{forces[id1][0] - fx, forces[id1][1] - fy}
				forces[id2] = [2]float64{forces[id2][0] + fx, forces[id2][1] + fy}
			}
		}

		// Calculate attractive forces along edges
		for _, edge := range g.Edges {
			n1, ok1 := g.Nodes[edge.From]
			n2, ok2 := g.Nodes[edge.To]
			if !ok1 || !ok2 {
				continue
			}

			dx := n2.X - n1.X
			dy := n2.Y - n1.Y
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < 1 {
				dist = 1
			}

			// Attractive force
			attract := dist / 10
			fx := attract * dx / dist
			fy := attract * dy / dist

			forces[edge.From] = [2]float64{forces[edge.From][0] + fx, forces[edge.From][1] + fy}
			forces[edge.To] = [2]float64{forces[edge.To][0] - fx, forces[edge.To][1] - fy}
		}

		// Apply forces
		damping := 0.1
		for id, node := range g.Nodes {
			node.X += forces[id][0] * damping
			node.Y += forces[id][1] * damping

			// Keep within bounds
			node.X = math.Max(2, math.Min(float64(g.Width-2), node.X))
			node.Y = math.Max(1, math.Min(float64(g.Height-1), node.Y))
		}
	}
}

// Render renders the graph as ASCII art
func (g *Graph) Render() string {
	if len(g.Nodes) == 0 {
		return "No data to display"
	}

	// Create the canvas
	canvas := make([][]rune, g.Height)
	for i := range canvas {
		canvas[i] = make([]rune, g.Width)
		for j := range canvas[i] {
			canvas[i][j] = ' '
		}
	}

	// Draw edges first
	for _, edge := range g.Edges {
		n1, ok1 := g.Nodes[edge.From]
		n2, ok2 := g.Nodes[edge.To]
		if !ok1 || !ok2 {
			continue
		}

		drawLine(canvas, int(n1.X), int(n1.Y), int(n2.X), int(n2.Y))
	}

	// Draw nodes
	for _, node := range g.Nodes {
		x := int(node.X)
		y := int(node.Y)

		// Truncate label if needed
		label := node.Label
		if len(label) > 10 {
			label = label[:8] + ".."
		}

		// Draw node marker
		if y >= 0 && y < g.Height && x >= 0 && x < g.Width {
			canvas[y][x] = '●'
		}

		// Draw label
		labelStart := x - len(label)/2
		if labelStart < 0 {
			labelStart = 0
		}
		if labelStart+len(label) > g.Width {
			labelStart = g.Width - len(label)
		}
		if labelStart < 0 {
			labelStart = 0
			label = label[:g.Width]
		}

		labelY := y + 1
		if labelY >= g.Height {
			labelY = y - 1
		}
		if labelY >= 0 && labelY < g.Height {
			for i, c := range label {
				if labelStart+i >= 0 && labelStart+i < g.Width {
					canvas[labelY][labelStart+i] = c
				}
			}
		}
	}

	// Convert canvas to string
	var lines []string
	for _, row := range canvas {
		lines = append(lines, string(row))
	}

	return strings.Join(lines, "\n")
}

// drawLine draws a line between two points using Bresenham's algorithm
func drawLine(canvas [][]rune, x1, y1, x2, y2 int) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	if x1 >= x2 {
		sx = -1
	}
	sy := 1
	if y1 >= y2 {
		sy = -1
	}
	err := dx - dy

	height := len(canvas)
	width := 0
	if height > 0 {
		width = len(canvas[0])
	}

	for {
		if y1 >= 0 && y1 < height && x1 >= 0 && x1 < width {
			if canvas[y1][x1] == ' ' {
				// Choose line character based on direction
				if dx > dy*2 {
					canvas[y1][x1] = '─'
				} else if dy > dx*2 {
					canvas[y1][x1] = '│'
				} else if (sx > 0 && sy > 0) || (sx < 0 && sy < 0) {
					canvas[y1][x1] = '╲'
				} else {
					canvas[y1][x1] = '╱'
				}
			}
		}

		if x1 == x2 && y1 == y2 {
			break
		}

		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// RenderSimple renders a simple text-based graph (for smaller displays)
func (g *Graph) RenderSimple() string {
	if len(g.Nodes) == 0 {
		return "No connections to display"
	}

	var lines []string
	lines = append(lines, "Network Connections:")
	lines = append(lines, "")

	// Build adjacency list
	connections := make(map[string][]string)
	for _, edge := range g.Edges {
		if n1, ok := g.Nodes[edge.From]; ok {
			if n2, ok := g.Nodes[edge.To]; ok {
				label := edge.Label
				if label == "" {
					label = "connected to"
				}
				connections[n1.Label] = append(connections[n1.Label], fmt.Sprintf("%s %s", label, n2.Label))
			}
		}
	}

	// Render connections
	for node, conns := range connections {
		lines = append(lines, fmt.Sprintf("• %s:", node))
		for _, conn := range conns {
			lines = append(lines, fmt.Sprintf("  └─ %s", conn))
		}
		lines = append(lines, "")
	}

	return strings.Join(lines, "\n")
}
