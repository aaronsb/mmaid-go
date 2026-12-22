package layout

import (
	"testing"

	"github.com/aaronsb/mmaid-go/internal/graph"
)

func TestAssignPortsTwoApartAlongTheBottom(t *testing.T) {
	g := graph.NewGraph()
	g.Direction = graph.DirTD
	for _, id := range []string{"A", "B", "C", "D"} {
		g.AddNode(&graph.Node{ID: id, Label: id})
	}
	for _, tgt := range []string{"B", "C", "D"} {
		g.AddEdge(graph.NewEdge("A", tgt))
	}
	l := ComputeLayout(g, 4, 2, 0)
	centre := func(id string) int {
		p := l.Placements[id]
		return p.DrawX + p.DrawWidth/2
	}
	ports := l.AssignPorts([]PortRequest{
		{Node: "A", Side: Bottom, Other: centre("B")},
		{Node: "A", Side: Bottom, Other: centre("C")},
		{Node: "A", Side: Bottom, Other: centre("D")},
	})
	if ports[1]-ports[0] != PortStep || ports[2]-ports[1] != PortStep {
		t.Errorf("ports %v, want them %d apart", ports, PortStep)
	}
}

func TestFillWidthGoesBetweenNodes(t *testing.T) {
	g := graph.NewGraph()
	g.Direction = graph.DirLR
	for _, id := range []string{"A", "B"} {
		g.AddNode(&graph.Node{ID: id, Label: id})
	}
	g.AddEdge(graph.NewEdge("A", "B"))
	natural := ComputeLayout(g, 4, 2, 0)
	wide := ComputeLayout(g, 4, 2, 100)

	trailing := wide.Placements["B"].Grid.Col + 2
	if got, want := wide.ColWidths[trailing], natural.ColWidths[trailing]; got != want {
		t.Errorf("gap past the last node is %d wide, want its natural %d", got, want)
	}
	if w, _ := wide.Extent(); w != 100 {
		t.Errorf("layout is %d wide, want 100", w)
	}
	if got, want := wide.Placements["A"].DrawWidth, natural.Placements["A"].DrawWidth; got != want {
		t.Errorf("box is %d wide, want its content's %d", got, want)
	}
}

func TestGrowForPortsKeepsGridCells(t *testing.T) {
	g := graph.NewGraph()
	g.Direction = graph.DirLR
	for _, id := range []string{"A", "B"} {
		g.AddNode(&graph.Node{ID: id, Label: id})
	}
	g.AddEdge(graph.NewEdge("A", "B"))
	l := ComputeLayout(g, 4, 2, 0)
	cell := l.Placements["B"].Grid
	l.GrowForPorts(g, map[string][4]int{"B": {Top: 5}}, 4, 2, 0)
	if lo, hi := l.PortRange(l.Placements["B"], Top); hi-lo+1 < PortSpan(5) {
		t.Errorf("top holds %d cells, want %d", hi-lo+1, PortSpan(5))
	}
	if got := l.Placements["B"].Grid; got != cell {
		t.Errorf("B moved from %v to %v", cell, got)
	}
}
