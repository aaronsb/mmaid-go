---
status: Accepted
date: 2026-12-12
deciders:
  - aaronsb
  - alecuba16
related:
  - ADR-102
  - ADR-103
---

# ADR-105: Content-fit node boxes, two-cell port spacing, border snapping

## Context

Three defects show up together in dense flowcharts (issue #45).

`AssignPorts` spreads the edges of one node side across consecutive cells,
so two bottom edges take offsets 0 and 1 and draw `┬┬`; five edges draw
`┬┬┬┬┬`. The glyphs read as a broken border rather than as separate edges.

A node's box is the sum of the three grid columns of its block. Every
node in the same layer is normalized to the layer's widest node, the
fill-width scaling adds its slack to node columns, and a box with an
8-char label draws 27 cells wide. The box also cannot shrink below a
label wider than `MaxNormalizedWidth` once normalization caps the column.

When a box does not span its full grid block, the grid centre of the
attach cell no longer sits on the box border, so an edge's first arm
floats in the gap one cell off the border and trips the structural lint.

## Decision

### Ports spread two cells apart along the top and bottom

Ports on the top or bottom of a node sit two cells apart when the side has room, and one apart only when it does not. Two edges from one side read as two attachments, not a run of stubs. Node sizing reserves that room, and a side with two ports gets enough for one of them to stay on the centre, so the edge to a node straight above or below does not bend.

Ports on the left and right sit one row apart. A terminal row is about twice as tall as a cell is wide, so neighbouring rows already read apart. A one-line node has three usable rows, and spreading two ports over them would take both off the centre and bend the edge that could run straight.

### A side that routing overfills grows

Sizing works from the sides each edge prefers, and the router may choose another. When a routed side is too short for its ports at their spacing, the layout is sized again with the counts routing produced and the edges are routed once more. Nodes keep their grid cells. This happens at most once per render.

### Boxes hug their content

Each placement records its own content width and height (label plus
padding, plus the port allowance). The drawn box shrinks to that size,
centred in the shared grid block, and the shrink preserves the block's
parity so the side centre stays exactly on the grid centre the edges
anchor their stubs to. Per-layer normalization is retired: a shared
column keeps its widest node's width and never shrinks below a label
that would not fit. The fill-width scaling moves from node columns to the
gap columns between nodes, so the slack widens corridors instead of boxes.
The gap past the last node takes none, and a diagram one node wide keeps
its natural width.

### Edge ends snap to the drawn border

The first and last points of an edge's draw path snap to the box border
of the side they attach to. A subgraph end keeps its grid attach cell,
which the border-crossing anchor already aligns.

### The left edge gets room when something needs it

A narrow box in the first column sits against the left edge, with no room beside it. A note on the left of its node shifts the layout right by the space the note needs. When routing shortens or drops a label on an edge that ends in the first column, the layout shifts right by that label's width and the edges are routed again. The margin is kept only if fewer labels are cut and the diagram still fits the terminal.

### The A* bound rises

The pathfinder's iteration bound rises from 5000 to 50000 so a detour
around reserved label cells is found before the straight-line fallback,
which is what let an edge cross box interiors in dense graphs.

## Consequences

Boxes shrink to their labels, and the width they give up goes to the gaps, so a diagram that fills the terminal has longer edges in place of wider boxes. A diagram one node wide becomes much narrower. 23 golden frames were re-recorded.

Regression tests cover the invariants: no edge cell inside a box interior, no neighbouring edge ends on a top or bottom border, a level edge stays straight beside a second edge, fill width stays between nodes, and box width equals content width plus padding within two cells.

A render whose routing overfills a side is laid out and routed again, and one that cuts a label in the first column is routed once more. The higher A* bound costs time only on graphs that reach the old one: a random graph of 80 nodes and 160 labelled edges went from 0.8 to 1.9 seconds, and its dropped-label warnings from 8 to 2. The straight-line fallback remains for a search that still finds nothing.

## Alternatives Considered

- **Keep one-cell port spacing.** Rejected: `┬┬` is the reported defect.
- **Two-row spacing on the left and right.** Rejected: it bends the straight
  edge out of every one-line node that has a second edge on that side.
- **Independent widths per grid column.** Rejected: the three-column
  block is what attach cells, port ranges, and the collision grid are
  built on; a per-node column breaks the edge geometry.
- **Deduplicate stacked stub glyphs in the renderer.** Rejected: it
  hides the symptom and leaves the ports overlapping in the grid.
