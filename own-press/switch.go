package main

import (
	"context"
	"strings"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func (p *press) targetEdition() int {
	if p.pending != nil {
		return *p.pending
	}
	return p.Edition
}

// Patch the fixed chrome so feedback doesn't require typesetting the old article.
func (p *press) requestEdition(index int) error {
	n := len(editions())
	index = (index + n) % n
	if index == p.targetEdition() {
		return nil
	}
	if p.restoreNotice != nil {
		p.page.Probe().PatchDisplay(p.restoreNotice)
		p.restoreNotice = nil
	}
	if index == p.Edition {
		p.pending = nil
		p.page.SetTick(nil)
		return nil
	}
	p.pending = &index
	p.page.SetTick(p.showNotice)
	return nil
}

func (p *press) showNotice(context.Context) error {
	if p.pending == nil {
		p.page.SetTick(nil)
		return nil
	}
	p.paintNotice()

	// The window may batch several updates before painting. Allow two
	// frames for feedback and coalesce rapid selections without sleeping.
	start := time.Now()
	p.page.SetTick(func(ctx context.Context) error {
		if time.Since(start) < time.Second/30 {
			return nil
		}
		return p.finishEdition(ctx)
	})
	return nil
}

func (p *press) paintNotice() {
	ed := editions()[*p.pending]
	tab, ok := p.page.BoxByID("pick-ed-" + ed.ID)
	d := p.page.Probe().Display()
	if !ok || d == nil {
		return
	}
	label := ownframe.Text(d, tab)
	if label == nil {
		return
	}
	original := *label
	x, _, w, _ := ownframe.BoxUnits(d, tab)
	label.Text = "•••"
	label.X = x + w/2 - label.Size*.53
	label.R, label.G, label.B = 1, .60, .43

	// Article text can share the footer's coordinates when scrolled.
	var caption *ownframe.DisplayOp
	var previous string
	prefix := p.edition().Name + " · "
	for i := range d.Ops {
		op := &d.Ops[i]
		if strings.HasPrefix(op.Text, prefix) {
			caption, previous = op, op.Text
			op.Text = "Loading " + shortName(ed) + "…"
			break
		}
	}
	p.restoreNotice = func(current *ownframe.Display) {
		if current != d {
			return
		}
		*label = original
		if caption != nil {
			caption.Text = previous
		}
	}
}

func (p *press) finishEdition(ctx context.Context) error {
	p.page.SetTick(nil)
	if p.pending == nil {
		return nil
	}
	index := *p.pending
	p.pending, p.restoreNotice = nil, nil
	p.setEdition(index)
	p.commit()
	return p.page.Redraw(ctx)
}
