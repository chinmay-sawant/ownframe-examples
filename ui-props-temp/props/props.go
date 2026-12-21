// Package props builds the TEMPORARY page that checks the seven UI properties
// blinkless exports. The desktop command and the Android bind share it.
package props

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"

	"github.com/chinmay-sawant/ownframe"
)

const doc = `<!DOCTYPE html><html><head><style>
body{font:14px sans-serif;margin:16px;background:#fff;color:#1a1f24}
h2{font-size:15px;margin:14px 0 6px}
.t{border:1px solid #889;padding:10px;margin:4px 0;background:#f4f7fc}
.kid{margin-top:6px;padding:6px;background:#dde8fa;border:1px dashed #557}
.hit{display:block;padding:6px 12px;background:#cfe;border:1px solid #384;margin:4px 0}
#hud{font:12px monospace;color:#555}
</style></head><body>
<h1 style="font-size:18px;margin:0">UI properties manual check</h1>
<div id="hud">Move the mouse over each box and watch the pointer. Click the green boxes.</div>

<h2>1. cursor (hover each box, watch the pointer)</h2>
<div id="c-pointer" class="t" style="cursor:pointer">cursor: pointer (hand)
  <div id="c-kid" class="kid">child, no cursor declared: should also be a hand (inherits)</div></div>
<div id="c-cross" class="t" style="cursor:crosshair">cursor: crosshair</div>
<div id="c-move" class="t" style="cursor:move">cursor: move</div>
<div id="c-no" class="t" style="cursor:not-allowed">cursor: not-allowed</div>
<div id="c-text" class="t" style="cursor:url(cursor-dot.png) 12 12, text">cursor: url(cursor-dot.png) 12 12, text (a red dot centred on the pointer replaces the arrow)</div>
<div id="c-missing" class="t" style="cursor:url(nothere.png) 2 2, pointer">cursor: url(nothere.png) 2 2, pointer (image missing: falls back to the hand)</div>
<div id="c-ew" class="t" style="cursor:ew-resize">cursor: ew-resize (left-right arrows)</div>

<h2>2. pointer-events (click each green box, read its counter)</h2>
<div class="t">
  <div id="pe-ok" class="hit">A: normal box. Clicks: <b>{{.A}}</b></div>
  <div id="pe-none" class="hit" style="pointer-events:none">B: pointer-events none. Clicks: <b>{{.B}}</b> (must stay 0, the click goes to the page behind)</div>
  <div id="pe-parent" style="pointer-events:none;padding:6px;border:1px dashed #889;margin-top:6px">
    parent (none). Parent clicks: <b>{{.P}}</b> (must stay 0)
    <div id="pe-back" class="hit" style="pointer-events:auto">C: child auto. Clicks: <b>{{.C}}</b> (must go up)</div>
  </div>
</div>

<h2>3. user-select (drag across the text)</h2>
<div id="us-none" class="t" style="user-select:none">user-select: none. You must NOT be able to highlight this.
  <div id="us-kid" class="kid">child of a none parent: also must NOT highlight.</div></div>
<div id="us-text" class="t">No declaration: this line SHOULD highlight when you drag across it.</div>

<h2>4. caret-color (click into the field and look at the caret)</h2>
<input id="caret" value="click here, the caret should be GREEN" style="caret-color:#00aa44;width:360px;font-size:14px">
<h2>5. resize (drag the corner grip)</h2>
<div class="t">resize: drag the small dotted grip in the bottom-right corner. The cursor changes over it. The textarea only grows taller (vertical), the div both ways. Min size is 20px. appearance and touch-action still have no desktop effect.</div>
<textarea id="rs" style="resize:vertical;width:260px;height:50px">resize: vertical</textarea>
<div id="rb" style="resize:both;overflow:auto;width:200px;height:60px;background:#e8f0e0;border:1px solid #686">resize: both (drag the corner)</div>
<button id="ap" style="appearance:none">appearance: none</button>
<h2>6. appearance (checkbox and radio)</h2>
<div class="t">appearance on checkbox and radio. Left pair: default, you see the native checked box and dot. Right pair: appearance none, the native box and dot disappear and only the plain border remains.<br>
<input id="cb1" type="checkbox" checked> <input id="rd1" type="radio" checked>
&nbsp;&nbsp;&nbsp;
<input id="cb2" type="checkbox" checked style="appearance:none;border:1px solid #1f4b99;width:13px;height:13px"> <input id="rd2" type="radio" checked style="appearance:none;border:1px solid #1f4b99;width:13px;height:13px;border-radius:7px"></div>
<h2>7. touch-action (TOUCHSCREEN or Android only, a mouse cannot test this)</h2>
<div class="t">This page is taller than the window on purpose. Put one finger on each zone and drag.</div>
<div id="ta-auto" class="t" style="touch-action:auto;height:90px">ZONE 1, touch-action: auto. Dragging up or down must scroll the page.</div>
<div id="ta-none" class="t" style="touch-action:none;height:90px;background:#fdd">ZONE 2, touch-action: none. Dragging here must NOT scroll the page at all. Two fingers must not zoom.</div>
<div id="ta-panx" class="t" style="touch-action:pan-x;height:90px;background:#fed">ZONE 3, touch-action: pan-x. Vertical drags must NOT scroll the page.</div>
<div id="ta-pany" class="t" style="touch-action:pan-y;height:90px;background:#def">ZONE 4, touch-action: pan-y. Vertical drags scroll, but two fingers must not pinch-zoom.</div>
<div id="ta-pinch" class="t" style="touch-action:pan-y pinch-zoom;height:90px;background:#dfd">ZONE 5, pan-y pinch-zoom. Vertical drags scroll and two fingers may zoom.</div>
<div style="height:500px;background:#f4f4f4;border:1px dashed #999;margin-top:6px">Tail space so the page can scroll (touch-action: auto here).</div>
</body></html>`

const (
	dotSize   = 24
	dotRadius = 10.5
	dotRim    = 2.0

	dotCentreDiv = 2
	fillRed      = 230
	fillGreen    = 30
	rimRed       = 40
	rimGreen     = 10
	alphaOpaque  = 255

	winWidth  = 900
	winHeight = 820
)

// cursorDotPNG draws a red filled circle with a dark outline, dotSize square.
func cursorDotPNG() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, dotSize, dotSize))
	c := float64(dotSize-1) / dotCentreDiv
	for y := 0; y < dotSize; y++ {
		for x := 0; x < dotSize; x++ {
			dx, dy := float64(x)-c, float64(y)-c
			d2 := dx*dx + dy*dy
			switch {
			case d2 <= (dotRadius-dotRim)*(dotRadius-dotRim):
				img.Set(x, y, color.NRGBA{R: fillRed, G: fillGreen, B: fillGreen, A: alphaOpaque})
			case d2 <= dotRadius*dotRadius:
				img.Set(x, y, color.NRGBA{R: rimRed, G: rimGreen, B: rimGreen, A: alphaOpaque})
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}

	return buf.Bytes()
}

// clickCounts is the template data for the pointer-events section: one
// counter per box, so a click that lands on the wrong box is visible.
type clickCounts struct {
	A, B, C, P int
}

// wireClicks counts clicks per element id. pe-none has pointer-events none,
// so its counter must stay 0 and the click goes to what is behind it.
func wireClicks(p *ownframe.Page) {
	counts := &clickCounts{}
	p.SetData(counts)

	p.Handle(ownframe.Handlers{
		Click: func(_ context.Context, box ownframe.Box) error {
			switch box.ID {
			case "pe-ok":
				counts.A++
			case "pe-none":
				counts.B++
			case "pe-back":
				counts.C++
			case "pe-parent":
				counts.P++
			default:
				return nil
			}

			p.SetData(counts)

			return nil
		},
	})
}

// New builds the page with click counters and the cursor image registered.
func New() (*ownframe.Page, error) {
	p, err := ownframe.New(ownframe.Config{Title: "UI props check", HTML: doc, Width: winWidth, Height: winHeight})
	if err != nil {
		return nil, err
	}

	wireClicks(p)
	p.SetImage("cursor-dot.png", cursorDotPNG())

	return p, nil
}
