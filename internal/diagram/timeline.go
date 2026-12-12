package diagram

import (
	"regexp"
	"strings"

	"github.com/alecuba16/mmaid-go/internal/glyph"
	"github.com/alecuba16/mmaid-go/internal/renderer"
	"github.com/alecuba16/mmaid-go/internal/textwidth"
)

// timelineEvent holds one or more items at a time point.
type timelineEvent struct {
	period string
	items  []string
}

// timelineData holds the parsed timeline.
type timelineData struct {
	title  string
	events []timelineEvent
}

var (
	reTimelineHeader = regexp.MustCompile(`(?i)^\s*timeline\s*$`)
	reTimelineTitle  = regexp.MustCompile(`(?i)^\s*title\s+(.+)$`)
)

func parseTimeline(source string) *timelineData {
	td := &timelineData{}
	lines := strings.Split(source, "\n")

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "%%") {
			continue
		}
		if reTimelineHeader.MatchString(trimmed) {
			continue
		}
		if m := reTimelineTitle.FindStringSubmatch(trimmed); m != nil {
			td.title = strings.TrimSpace(m[1])
			continue
		}

		// "section X" lines become period labels for subsequent events
		if strings.HasPrefix(strings.ToLower(trimmed), "section ") {
			td.events = append(td.events, timelineEvent{
				period: strings.TrimSpace(trimmed[8:]),
			})
			continue
		}

		// Event line: "period : item1 : item2" or continuation ": item"
		parts := strings.Split(trimmed, ":")
		if len(parts) >= 2 {
			period := strings.TrimSpace(parts[0])
			var items []string
			for _, p := range parts[1:] {
				item := strings.TrimSpace(p)
				if item != "" {
					items = append(items, item)
				}
			}
			if period != "" {
				td.events = append(td.events, timelineEvent{period: period, items: items})
			} else if len(td.events) > 0 {
				// Continuation line — append items to last event
				td.events[len(td.events)-1].items = append(td.events[len(td.events)-1].items, items...)
			}
		}
	}

	return td
}

// timelineChars holds the box-drawing characters for timeline rendering.
type timelineChars struct {
	hLine, dot, tl, tr, bl, br, vLine rune
}

func getTimelineChars(useASCII bool) timelineChars {
	if useASCII {
		return timelineChars{'-', 'o', '+', '+', '+', '+', '|'}
	}
	return timelineChars{'─', '●', '╭', '╮', '╰', '╯', '│'}
}

// computeTimelineColWidth returns the column width needed for horizontal layout.
func computeTimelineColWidth(td *timelineData) int {
	colWidth := 0
	for _, e := range td.events {
		if textwidth.String(e.period) > colWidth {
			colWidth = textwidth.String(e.period)
		}
		for _, item := range e.items {
			if textwidth.String(item)+4 > colWidth {
				colWidth = textwidth.String(item) + 4
			}
		}
	}
	return colWidth + 2
}

// RenderTimeline parses and renders a Mermaid timeline diagram.
// Automatically switches to vertical layout when horizontal won't fit in the terminal.
func RenderTimeline(source string, cs renderer.CharSet, theme *renderer.Theme) *renderer.Canvas {
	td := parseTimeline(source)
	if len(td.events) == 0 {
		c := renderer.NewCanvas(30, 1)
		c.PutText(0, 0, "[timeline] no events", "default")
		return c
	}

	colWidth := computeTimelineColWidth(td)
	horizontalWidth := len(td.events)*colWidth + 2
	termW := usableWidth()

	if horizontalWidth > termW {
		return renderTimelineVertical(td, cs, theme)
	}
	return renderTimelineHorizontal(td, cs, theme, colWidth)
}

// renderTimelineHorizontal renders the timeline with a horizontal axis.
func renderTimelineHorizontal(td *timelineData, cs renderer.CharSet, theme *renderer.Theme, colWidth int) *renderer.Canvas {
	useASCII := cs.ASCII
	ch := getTimelineChars(useASCII)

	maxItems := 0
	for _, e := range td.events {
		if len(e.items) > maxItems {
			maxItems = len(e.items)
		}
	}

	titleRows := 0
	if td.title != "" {
		titleRows = 2
	}
	itemHeight := maxItems * 3
	axisRow := titleRows + itemHeight
	periodRow := axisRow + 1

	canvasWidth := len(td.events)*colWidth + 2
	canvasHeight := periodRow + 2

	c := renderer.NewCanvas(canvasWidth, canvasHeight)
	c.SetCharSet(cs)
	useRegion := theme != nil && theme.HasDepthColors()

	if useRegion {
		for r := 0; r < canvasHeight; r++ {
			for col := 0; col < canvasWidth; col++ {
				c.SetFill(r, col, "subgraph_fill")
			}
		}
	}

	if td.title != "" {
		titleCol := (canvasWidth - textwidth.String(td.title)) / 2
		if titleCol < 0 {
			titleCol = 0
		}
		c.PutText(0, titleCol, td.title, "bold_label")
	}

	// Axis line, from the first event's dot to the last.
	if n := len(td.events); n > 0 {
		c.Segment(axisRow, colWidth/2, axisRow, (n-1)*colWidth+colWidth/2, glyph.Light, false, "edge")
	}

	for i, e := range td.events {
		centerX := i*colWidth + colWidth/2

		c.Put(axisRow, centerX, ch.dot, "arrow")

		periodStyle := "label"
		if useRegion {
			periodStyle = "_ansi:" + theme.RegionTextStyle(i, 0)
		}
		labelX := centerX - textwidth.String(e.period)/2
		if labelX < 0 {
			labelX = 0
		}
		c.PutText(periodRow, labelX, e.period, periodStyle)

		for j, item := range e.items {
			boxW := textwidth.String(item) + 2
			boxX := centerX - boxW/2
			if boxX < 0 {
				boxX = 0
			}
			boxBottom := axisRow - 1 - j*3
			boxTop := boxBottom - 2

			borderStyle := "node"
			labelStyle := "label"
			if useRegion {
				borderStyle = "_ansi:" + theme.RegionBorderStyle(i, 1)
				labelStyle = "_ansi:" + theme.RegionLabelStyle(i, 1)
			}

			c.PutBox(boxTop, boxX, ch.tl, borderStyle)
			c.DrawHorizontal(boxTop, boxX, boxX+boxW, glyph.Light, borderStyle)
			c.PutBox(boxTop, boxX+boxW, ch.tr, borderStyle)

			c.PutBox(boxTop+1, boxX, ch.vLine, borderStyle)
			c.PutText(boxTop+1, boxX+1, " "+item+" ", labelStyle)
			c.PutBox(boxTop+1, boxX+boxW, ch.vLine, borderStyle)

			c.PutBox(boxTop+2, boxX, ch.bl, borderStyle)
			c.DrawHorizontal(boxTop+2, boxX, boxX+boxW, glyph.Light, borderStyle)
			c.PutBox(boxTop+2, boxX+boxW, ch.br, borderStyle)

			if useRegion {
				fillStyle := "_ansi:" + theme.RegionStyle(i, 1)
				for row := boxTop; row <= boxTop+2; row++ {
					for col := boxX; col <= boxX+boxW; col++ {
						c.SetFill(row, col, fillStyle)
					}
				}
			}
			for col := boxX + 1; col < boxX+boxW; col++ {
				if c.Get(boxTop+1, col) == ' ' {
					c.SetStyle(boxTop+1, col, borderStyle)
				}
			}
		}
	}

	return c
}

// renderTimelineVertical renders the timeline with a vertical axis.
// Used when horizontal layout would exceed terminal width.
func renderTimelineVertical(td *timelineData, cs renderer.CharSet, theme *renderer.Theme) *renderer.Canvas {
	useASCII := cs.ASCII
	ch := getTimelineChars(useASCII)
	useRegion := theme != nil && theme.HasDepthColors()

	// Compute layout dimensions
	maxPeriodW := 0
	maxItemW := 0
	for _, e := range td.events {
		if textwidth.String(e.period) > maxPeriodW {
			maxPeriodW = textwidth.String(e.period)
		}
		for _, item := range e.items {
			if textwidth.String(item) > maxItemW {
				maxItemW = textwidth.String(item)
			}
		}
	}

	// Layout columns:
	// [period label right-aligned] [gap] [axis dot] [gap] [item boxes]
	periodCol := maxPeriodW // right edge of period labels
	axisCol := periodCol + 2
	boxStartCol := axisCol + 2
	boxInnerW := maxItemW + 2                  // +2 for padding spaces inside box
	canvasWidth := boxStartCol + boxInnerW + 2 // +2 for box borders

	// Height: title + each event takes 3 rows (box height) * max(1, items) + 1 gap
	titleRows := 0
	if td.title != "" {
		titleRows = 2
	}

	totalRows := titleRows
	for _, e := range td.events {
		items := len(e.items)
		if items == 0 {
			items = 1
		}
		totalRows += items*3 + 1 // each item box is 3 rows, +1 gap between events
	}
	totalRows++ // trailing space

	c := renderer.NewCanvas(canvasWidth, totalRows)
	c.SetCharSet(cs)

	if useRegion {
		for r := 0; r < totalRows; r++ {
			for col := 0; col < canvasWidth; col++ {
				c.SetFill(r, col, "subgraph_fill")
			}
		}
	}

	if td.title != "" {
		titleX := (canvasWidth - textwidth.String(td.title)) / 2
		if titleX < 0 {
			titleX = 0
		}
		c.PutText(0, titleX, td.title, "bold_label")
	}

	// The axis runs from the first dot or connector to the last; its extent
	// is collected while the events are drawn and the segment merges with
	// the connector tees afterwards.
	axisTop, axisBot := -1, -1
	onAxis := func(r int) {
		if axisTop < 0 || r < axisTop {
			axisTop = r
		}
		axisBot = max(axisBot, r)
	}

	// Draw each event
	row := titleRows
	for i, e := range td.events {
		items := e.items
		if len(items) == 0 {
			items = []string{}
		}
		eventHeight := len(items) * 3
		if eventHeight == 0 {
			eventHeight = 1
		}

		// Dot on axis at the vertical center of this event's boxes
		dotRow := row + eventHeight/2
		c.Put(dotRow, axisCol, ch.dot, "arrow")
		onAxis(dotRow)

		// Period label to the left of the axis, right-aligned
		periodStyle := "label"
		if useRegion {
			periodStyle = "_ansi:" + theme.RegionTextStyle(i, 0)
		}
		labelX := periodCol - textwidth.String(e.period)
		if labelX < 0 {
			labelX = 0
		}
		c.PutText(dotRow, labelX, e.period, periodStyle)

		// Item boxes to the right of the axis
		for j, item := range e.items {
			boxTop := row + j*3
			boxX := boxStartCol
			boxW := textwidth.String(item) + 2

			borderStyle := "node"
			labelStyle := "label"
			if useRegion {
				borderStyle = "_ansi:" + theme.RegionBorderStyle(i, 1)
				labelStyle = "_ansi:" + theme.RegionLabelStyle(i, 1)
			}

			c.PutBox(boxTop, boxX, ch.tl, borderStyle)
			c.DrawHorizontal(boxTop, boxX, boxX+boxW, glyph.Light, borderStyle)
			c.PutBox(boxTop, boxX+boxW, ch.tr, borderStyle)

			c.PutBox(boxTop+1, boxX, ch.vLine, borderStyle)
			c.PutText(boxTop+1, boxX+1, " "+item+" ", labelStyle)
			c.PutBox(boxTop+1, boxX+boxW, ch.vLine, borderStyle)

			c.PutBox(boxTop+2, boxX, ch.bl, borderStyle)
			c.DrawHorizontal(boxTop+2, boxX, boxX+boxW, glyph.Light, borderStyle)
			c.PutBox(boxTop+2, boxX+boxW, ch.br, borderStyle)

			if useRegion {
				fillStyle := "_ansi:" + theme.RegionStyle(i, 1)
				for fr := boxTop; fr <= boxTop+2; fr++ {
					for fc := boxX; fc <= boxX+boxW; fc++ {
						c.SetFill(fr, fc, fillStyle)
					}
				}
			}
			for col := boxX + 1; col < boxX+boxW; col++ {
				if c.Get(boxTop+1, col) == ' ' {
					c.SetStyle(boxTop+1, col, borderStyle)
				}
			}

			// Connector from the axis to the box side; both ends become tees.
			c.Segment(boxTop+1, axisCol, boxTop+1, boxX, glyph.Light, false, "edge")
			onAxis(boxTop + 1)
		}

		row += eventHeight + 1
	}
	if axisTop >= 0 {
		c.Segment(axisTop, axisCol, axisBot, axisCol, glyph.Light, false, "edge")
	}

	return c
}
