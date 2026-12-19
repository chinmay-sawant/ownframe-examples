package main

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

func ledeY(t *testing.T, html string) string {
	pg, _ := ownframe.New(ownframe.Config{Title: "x", Width: 1280, Height: 820, Render: func(w io.Writer, _ any) error { _, err := io.WriteString(w, html); return err }})
	pg.SetData(1)
	if err := pg.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, op := range pg.Probe().Display().Ops {
		if strings.HasPrefix(op.Text, "he ") {
			return fmt.Sprintf("y=%.0f", op.Y)
		}
	}
	return "none"
}

func TestZZDump(t *testing.T) {
	p := newPressState()
	var sb strings.Builder
	if err := renderView(&sb, p); err != nil {
		t.Fatal(err)
	}
	h := sb.String()
	a := p.article()
	var all []string
	for _, blk := range a.Blocks {
		all = append(all, blk.HTML)
	}
	joined := strings.Join(all, "")
	h = strings.Replace(h, joined, a.Blocks[0].HTML, 1)
	ed := p.edition().CSS
	_ = strings.Split(ed, "\n")
	pg, _ := ownframe.New(ownframe.Config{Title: "x", Width: 1280, Height: 820, Render: func(w io.Writer, _ any) error { _, err := io.WriteString(w, h); return err }})
	pg.SetData(1)
	if err := pg.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	for i, op := range pg.Probe().Display().Ops {
		if op.X > 264 && op.Y < 700 && i < 120 {
			fmt.Printf("%d kind=%v x=%.0f y=%.0f w=%.0f h=%.0f %.20q\n", i, op.Kind, op.X, op.Y, op.W, op.H, op.Text)
		}
	}
}
