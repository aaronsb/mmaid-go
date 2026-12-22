package renderer

import (
	"strings"
	"testing"

	"github.com/aaronsb/mmaid-go/internal/graph"
	"github.com/aaronsb/mmaid-go/internal/layout"
	"github.com/aaronsb/mmaid-go/internal/parser"
	"github.com/aaronsb/mmaid-go/internal/routing"
)

// flowchartRegressionSrcs are the shapes the routing regression checks run
// over: a chain, a fan-out, a diamond, a wide label and a dense graph with
// many labelled edges and back edges.
var flowchartRegressionSrcs = []string{
	"flowchart TD\n  a[alpha] --> b[beta]\n  b --> c[gamma]\n  c --> d[delta]\n",
	"flowchart TD\n  vm[\"vm web-1\"] --> nic0[\"nic0\"]\n  vm --> diskb[\"disk web-1-boot\"]\n  vm --> diskd[\"disk web-1-data\"]\n  diskb --> sa[\"sa\"]\n  diskd --> sa\n",
	"flowchart TD\n  s[start] --> c1[choice one]\n  s --> c2[choice two]\n  c1 --> j[join]\n  c2 --> j\n  j --> e[end]\n",
	"flowchart TD\n  w[\"wide label node right here\"] --> n[small]\n  n --> w2[\"another fairly wide label\"]\n",
	"flowchart TD\n  vm[\"vm web-1\"] --> nic0[\"nic0\"]\n  vm -->|\"boot disk\"| diskb[\"disk web-1-boot\"]\n  vm -->|\"data disk\"| diskd[\"disk web-1-data\"]\n  diskb -->|\"used by\"| sa[\"sa\"]\n  diskd -->|\"used by\"| sa\n  sa --> iam[\"iam policy\"]\n  iam --> vm\n  vm -->|\"source image\"| image[\"debian-12-bookworm-v20241115\"]\n  image --> diskb\n",
}

// routedEdgesOf lays a source out and routes its edges.
func routedEdgesOf(t *testing.T, src string) (*layout.GridLayout, []routing.RoutedEdge) {
	t.Helper()
	g := parser.ParseFlowchart(src)
	l := layout.ComputeLayout(g, 2, 2, 150)
	if len(l.Placements) == 0 {
		t.Fatal("no placements")
	}
	return l, routing.RouteEdges(g, l)
}

// TestEdgeNeverCrossesBoxInterior walks every routed edge's draw path and
// fails when a cell strictly inside a node box carries the edge's path.
func TestEdgeNeverCrossesBoxInterior(t *testing.T) {
	for _, src := range flowchartRegressionSrcs {
		l, routed := routedEdgesOf(t, src)
		nodeBox := make(map[routing.Point]bool)
		for _, p := range l.Placements {
			if p.Point {
				continue
			}
			for row := p.DrawY + 1; row < p.DrawY+p.DrawHeight-1; row++ {
				for col := p.DrawX + 1; col < p.DrawX+p.DrawWidth-1; col++ {
					nodeBox[routing.Point{Col: col, Row: row}] = true
				}
			}
		}
		for _, re := range routed {
			for i := 0; i+1 < len(re.DrawPath); i++ {
				a, b := re.DrawPath[i], re.DrawPath[i+1]
				dx, dy := sign(b.Col-a.Col), sign(b.Row-a.Row)
				for p := a; ; p = (routing.Point{Col: p.Col + dx, Row: p.Row + dy}) {
					if i > 0 || p != a {
						if nodeBox[p] {
							t.Errorf("%s: edge %s->%s crosses box interior at (%d,%d)", src, re.Edge.Source, re.Edge.Target, p.Col, p.Row)
						}
					}
					if p == b {
						break
					}
				}
			}
		}
	}
}

// crossingSrc is testdata/fixtures/flowchart-cross.mmd: the router puts more
// edges on the top of D than the preferred sides predict.
const crossingSrc = "graph LR\n  A --> B\n  A --> C\n  A --> D\n  B --> E\n  C --> E\n  D --> E\n  E --> A\n  B --> D\n"

// TestNoAdjacentPortStubs renders each shape and fails where two edge ends
// share neighbouring cells of a top or bottom border, like "┬┬" or "▼▼".
func TestNoAdjacentPortStubs(t *testing.T) {
	for _, src := range append([]string{crossingSrc}, flowchartRegressionSrcs...) {
		g := parser.ParseFlowchart(src)
		out := RenderGraph(g, UNICODE, 2, 2, true)
		for row, line := range strings.Split(out, "\n") {
			if run := adjacentStubs(line); run != "" {
				t.Errorf("%s: adjacent stubs %s in row %d\n%s", src, run, row, out)
			}
		}
	}
}

// adjacentStubs returns the first two neighbouring cells of a line that both
// hold a vertical edge end, or "".
func adjacentStubs(line string) string {
	const ends = "┬┴▼▲"
	cells := []rune(line)
	for i := 1; i < len(cells); i++ {
		if strings.ContainsRune(ends, cells[i-1]) && strings.ContainsRune(ends, cells[i]) {
			return string(cells[i-1 : i+1])
		}
	}
	return ""
}

func TestAdjacentStubsSeesARun(t *testing.T) {
	if got := adjacentStubs("└──┬┬──┘"); got != "┬┬" {
		t.Errorf("got %q, want the run", got)
	}
	if got := adjacentStubs("└─┬─┬──┘"); got != "" {
		t.Errorf("got %q for spaced stubs, want none", got)
	}
}

// TestLevelEdgeStaysStraight checks that a node with a second edge leaving
// the same side still draws a straight line to the node level with it, or
// straight below it.
func TestLevelEdgeStaysStraight(t *testing.T) {
	for _, src := range []string{
		"flowchart LR\n  A --> B\n  A --> C\n",
		"flowchart TD\n  A --> B\n  A --> C\n",
	} {
		_, routed := routedEdgesOf(t, src)
		if got := routed[0].DrawPath; len(got) != 2 {
			t.Errorf("%s: A to B turns: %v", src, got)
		}
	}
}

// TestBoxesHugContent checks each node box's width against the widest line
// of its wrapped label plus padding and borders, with two cells of slack.
func TestBoxesHugContent(t *testing.T) {
	for _, src := range flowchartRegressionSrcs {
		g := parser.ParseFlowchart(src)
		l := layout.ComputeLayout(g, 2, 2, 150)
		const paddingX, tolerance = 2, 2
		for id, p := range l.Placements {
			node := g.Nodes[id]
			if node == nil || p.Point {
				continue
			}
			widest := 0
			for _, line := range strings.Split(node.Label, "\\n") {
				if w := len([]rune(line)); w > widest {
					widest = w
				}
			}
			// contentWidth grows for ports on the busiest side
			need := widest + paddingX
			if m := 2*max(p.PortCount[0], p.PortCount[1]) - 1; m > need {
				need = m
			}
			if p.DrawWidth > need+2+tolerance {
				t.Errorf("%s: node %s box width %d, widest label line %d (want at most %d)", src, id, p.DrawWidth, widest, need+2+tolerance)
			}
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// render draws a graph the way the CLI does at 80 columns.
func render(g *graph.Graph) (*Canvas, string) {
	c := RenderGraphCanvas(g, UNICODE, 4, 2, true, 80)
	return c, c.ToString()
}

func TestLeftNoteLeavesTheNodeReadable(t *testing.T) {
	g := parser.ParseFlowchart("flowchart TD\n  Idle --> Busy\n")
	g.Notes = append(g.Notes, graph.GraphNote{Text: "waits for work", Position: "leftof", Target: "Idle"})
	_, out := render(g)
	for _, want := range []string{"│ waits for work │", "│  Idle  │"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
}

func TestParallelEdgesKeepBothLabels(t *testing.T) {
	for _, dir := range []string{"TD", "BT"} {
		_, out := render(parser.ParseFlowchart("flowchart " + dir + "\n  A -->|get user| B\n  A -->|put user| B\n"))
		for _, want := range []string{"get user", "put user"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: no %q in\n%s", dir, want, out)
			}
		}
	}
}

// TestCanvasCoversEveryPath uses an edge that runs past the last gap.
func TestCanvasCoversEveryPath(t *testing.T) {
	src := "flowchart TD\n  B --> B\n  B --> B\n  A -->|used by| B\n  A -->|used by| B\n  B --> A\n"
	_, out := render(parser.ParseFlowchart(src))
	for row, line := range strings.Split(out, "\n") {
		if strings.HasSuffix(strings.TrimRight(line, " "), "─") {
			t.Errorf("row %d ends in an open line\n%s", row, out)
		}
	}
}

// TestSideChangeKeepsPortSpacing routes an edge that takes another side of A
// in the second pass, after the ports there are handed out, and checks the
// distance between the ends along each top and bottom.
func TestSideChangeKeepsPortSpacing(t *testing.T) {
	g := parser.ParseFlowchart("flowchart LR\n  A --> B\n  B -->|used by| A\n  A --> C\n  C --> A\n")
	l := layout.ComputeLayout(g, 4, 2, 60)
	type side struct {
		node string
		dir  routing.AttachDir
	}
	ports := make(map[side][]int)
	for _, re := range routeFitted(g, l, routing.Ellipsis, 4, 2, 60, 80) {
		for _, end := range []struct {
			side
			port int
		}{
			{side{re.Edge.Source, re.StartDir}, re.StartPort},
			{side{re.Edge.Target, re.EndDir}, re.EndPort},
		} {
			if end.dir.Vertical() {
				continue
			}
			for _, other := range ports[end.side] {
				if d := end.port - other; d > -layout.PortStep && d < layout.PortStep {
					t.Errorf("%s side %v: ports %d and %d are closer than %d", end.node, end.dir, other, end.port, layout.PortStep)
				}
			}
			ports[end.side] = append(ports[end.side], end.port)
		}
	}
}
