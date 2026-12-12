---
status: Proposed
date: 2026-12-12
deciders:
  - TBD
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

### Ports spread two cells apart

Ports on one side sit at least two cells apart when the side has room,
one apart only when it does not. Node sizing reserves two cells per port
on the busiest side. Two edges from one side now read as two attachments,
not a run of stubs.

### Boxes hug their content

Each placement records its own content width and height (label plus
padding, plus the port allowance). The drawn box shrinks to that size,
centred in the shared grid block, and the shrink preserves the block's
parity so the side centre stays exactly on the grid centre the edges
anchor their stubs to. Per-layer normalization is retired: a shared
column keeps its widest node's width and never shrinks below a label
that would not fit. The fill-width scaling moves from node columns to gap
columns, so the slack widens corridors instead of boxes.

### Edge ends snap to the drawn border

The first and last points of an edge's draw path snap to the box border
of the side they attach to. A subgraph end keeps its grid attach cell,
which the border-crossing anchor already aligns.

### The A* bound rises

The pathfinder's iteration bound rises from 5000 to 50000 so a detour
around reserved label cells is found before the straight-line fallback,
which is what let an edge cross box interiors in dense graphs.

## Consequences

Golden frames get narrower throughout; 23 were re-recorded. Regression
tests cover the invariants: no edge cell inside a box interior, no
adjacent stub runs, box width equals content width plus padding within
two cells. Nodes sharing a grid column still share the column's width,
and the space a shrunk box frees is unused corridor, not extra box.

## Alternatives Considered

- **Keep one-cell port spacing.** Rejected: `┬┬` is the reported defect.
- **Independent widths per grid column.** Rejected: the three-column
  block is what attach cells, port ranges, and the collision grid are
  built on; a per-node column breaks the edge geometry.
- **Deduplicate stacked stub glyphs in the renderer.** Rejected: it
  hides the symptom and leaves the ports overlapping in the grid.
