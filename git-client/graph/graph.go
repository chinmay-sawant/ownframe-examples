// Package graph lays out a commit graph in lanes. It takes plain commit data
// (a hash and its parents, newest first) and returns one Row per commit.
// It knows nothing about git or the UI, so it is tested on hand-built lists.
package graph

// Commit is the input: a hash and the hashes of its parents.
type Commit struct {
	Hash    string
	Parents []string
}

// None marks a segment end that sits on the commit dot instead of a lane.
const None = -1

// Seg is one line inside a row. Top and Bottom are lane columns at the top
// and bottom edge of the row, or None when that end is the commit dot.
//
//	Seg{Top: 2, Bottom: 2}     a lane that passes through the row
//	Seg{Top: 3, Bottom: None}  lane 3 ends at the dot (a branch merges in)
//	Seg{Top: None, Bottom: 1}  the dot starts a line to lane 1 (a parent)
type Seg struct {
	Top    int
	Bottom int
	// Color is a stable index. A lane keeps it from where it opens to where
	// it closes, so a branch keeps its color down the page. The view takes
	// it modulo its palette size.
	Color int
}

// Row is the drawing for one commit.
type Row struct {
	// Lane is the column of the commit dot.
	Lane int
	// Color is the dot's color index.
	Color int
	// Merge is true for a commit with more than one parent.
	Merge bool
	// Segs are the lines in the row.
	Segs []Seg
	// Width is the number of lanes the row touches.
	Width int
}

// lane is one open column: it waits for the commit with this hash.
type lane struct {
	hash  string
	color int
}

// Layout assigns lanes to commits given in topological order, newest first.
// A parent that is not in the list keeps its lane open to the last row, which
// is how a page that stops mid-history looks.
func Layout(commits []Commit) []Row {
	var (
		lanes []lane
		next  int
		rows  = make([]Row, 0, len(commits))
	)

	for _, c := range commits {
		row, color := Row{Merge: len(c.Parents) > 1}, 0

		// Lanes already waiting for this commit end at its dot.
		matched := matchLanes(lanes, c.Hash)

		fresh := len(matched) == 0
		if fresh {
			slot := freeSlot(&lanes)
			lanes[slot] = lane{hash: c.Hash, color: next}
			next++
			matched = []int{slot}
		}

		row.Lane = matched[0]
		color = lanes[row.Lane].color
		row.Color = color
		row.Width = len(lanes)

		inMatched := make(map[int]bool, len(matched))
		for _, i := range matched {
			inMatched[i] = true
		}

		for i, l := range lanes {
			switch {
			case l.hash == "":
			case inMatched[i]:
				// A lane opened on this very row has nothing above it.
				if !fresh {
					row.Segs = append(row.Segs, Seg{Top: i, Bottom: None, Color: l.color})
				}
			default:
				row.Segs = append(row.Segs, Seg{Top: i, Bottom: i, Color: l.color})
			}
		}

		for _, i := range matched {
			lanes[i] = lane{}
		}

		next = routeParents(&lanes, &row, c.Parents, color, next)
		row.Width = max(row.Width, len(lanes))
		lanes = trim(lanes)
		rows = append(rows, row)
	}

	return rows
}

// matchLanes returns every lane waiting for hash, left to right.
func matchLanes(lanes []lane, hash string) []int {
	var out []int

	for i, l := range lanes {
		if l.hash == hash {
			out = append(out, i)
		}
	}

	return out
}

// freeSlot returns the leftmost free lane, opening one when all are taken.
func freeSlot(lanes *[]lane) int {
	for i, l := range *lanes {
		if l.hash == "" {
			return i
		}
	}

	*lanes = append(*lanes, lane{})

	return len(*lanes) - 1
}

// routeParents opens or reuses a lane for each parent and records the
// segments that leave the dot downward. The first parent continues in the
// dot's own lane.
func routeParents(lanes *[]lane, row *Row, parents []string, color, next int) int {
	for k, p := range parents {
		if k == 0 {
			(*lanes)[row.Lane] = lane{hash: p, color: color}
			row.Segs = append(row.Segs, Seg{Top: None, Bottom: row.Lane, Color: color})

			continue
		}

		if i := waiting(*lanes, p, row.Lane); i >= 0 {
			row.Segs = append(row.Segs, Seg{Top: None, Bottom: i, Color: (*lanes)[i].color})

			continue
		}

		slot := freeSlot(lanes)
		(*lanes)[slot] = lane{hash: p, color: next}
		row.Segs = append(row.Segs, Seg{Top: None, Bottom: slot, Color: next})
		next++
	}

	return next
}

// waiting finds a lane other than skip that already waits for hash.
func waiting(lanes []lane, hash string, skip int) int {
	for i, l := range lanes {
		if i != skip && l.hash == hash {
			return i
		}
	}

	return -1
}

// trim drops free lanes from the right edge so the graph stays narrow.
func trim(lanes []lane) []lane {
	for len(lanes) > 0 && lanes[len(lanes)-1].hash == "" {
		lanes = lanes[:len(lanes)-1]
	}

	return lanes
}

// MaxWidth is the widest row, the column count the view reserves.
func MaxWidth(rows []Row) int {
	w := 0
	for _, r := range rows {
		w = max(w, r.Width)
	}

	return w
}
