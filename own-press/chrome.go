package main

import (
	"fmt"
	"sync"
)

// chromeFont is the interface face: a clean grotesque with Liberation as
// the offline fallback. The reading sheet never inherits it.
const chromeFont = `"Manrope", "Inter", "Liberation Sans", sans-serif`

// chromeCSS styles the studio around the sheet: top bar, rail and status.
var (
	chromeOnce  sync.Once
	chromeCache string
)

func chromeCSS() string {
	chromeOnce.Do(func() { chromeCache = buildChromeCSS() })
	return chromeCache
}

func buildChromeCSS() string {
	return fmt.Sprintf(`
*{box-sizing:border-box}
html,body{margin:0;padding:0;background:#101216;min-height:100vh}
body{font:13px %[1]s;color:#e6e8ee}
.app{position:relative;min-height:100vh;background:#101216}
.topbar{position:fixed;left:0;right:0;top:0;height:%[2]dpx;z-index:20;display:flex;align-items:center;gap:18px;padding:0 20px;background:#14171d;border-bottom:1px solid #262a33}
.brand{display:flex;align-items:baseline;gap:3px;width:150px;flex:none}
.logo{font:30px "Playfair","DM Serif",Georgia,serif;color:#f5efe3;letter-spacing:-.01em}
.logo2{font:30px "Playfair Italic","Playfair",Georgia,serif;color:#e0a458}
.editions{display:flex;gap:5px;flex:1;min-width:0}
button{font:12px %[1]s;color:#cfd3dc;cursor:pointer;border:1px solid #2c313c;background:#1a1e26;border-radius:8px;padding:0 10px;height:32px;display:inline-flex;align-items:center;justify-content:center;gap:5px;line-height:1;transition:background-color .14s ease,color .14s ease,border-color .14s ease}
button:hover{background:#252a35;color:#ffffff;border-color:#3b4250}
button:active{background:#2f3542}
button:focus-visible{border-color:#e0a458}
.chip{height:34px;padding:0 9px 0 7px;font-weight:bold;font-size:12px}
.chip i{display:block;width:6px;height:16px;border-radius:2px}
.chip span{margin-left:3px}
.chip.on{background:#f3ead8;color:#1a1612;border-color:#f3ead8}
.chip.on:hover{background:#fff6e3;color:#1a1612}
.seg{display:flex;flex:none;border:1px solid #2c313c;border-radius:9px;overflow:hidden}
.segb{border:none;border-radius:0;height:32px;padding:0 14px;background:#171a21}
.segb.on{background:#e0a458;color:#1a1308;font-weight:bold}
.segb.on:hover{background:#ecb369;color:#1a1308}
.themes{display:flex;gap:7px;flex:none;align-items:center}
.tdot{width:26px;height:26px;padding:0;border-radius:50%%;border:2px solid #3a404c}
.tdot.on{border-color:#e0a458}
.t-light{background:#ffffff}
.t-dark{background:#15181e}
.t-sepia{background:#e8d6b3}
.t-paper{background:#f4efe4}
.rail{position:fixed;left:0;top:%[2]dpx;bottom:%[3]dpx;width:%[4]dpx;z-index:10;padding:14px 12px;display:flex;flex-direction:column;gap:10px;background:#12151b;border-right:1px solid #232730;overflow:hidden}
.card{border-radius:12px;background:#171b22;border:1px solid #252a34;padding:10px 12px}
.eyebrow{margin:0 0 7px;font-size:10px;letter-spacing:.14em;text-transform:uppercase;color:#7d8596;font-weight:bold}
.ed-card{background:#1d222b}
.edname{margin:0 0 4px;font:24px "Playfair","DM Serif",Georgia,serif;color:#f5efe3;line-height:1.1}
.tag{margin:0;color:#9aa2b2;line-height:1.4;font-size:12px}
.row{display:flex;align-items:center;gap:6px;height:30px}
.lab{width:62px;flex:none;color:#9aa2b2;font-size:12px}
.val{flex:1;text-align:center;color:#f1f3f8;font-weight:bold;font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mini{width:28px;height:26px;padding:0;font-size:15px;border-radius:7px}
.toggles{display:grid;grid-template-columns:1fr 1fr;gap:6px}
.tog{height:30px;font-size:11px;color:#8b93a4;background:#14171d}
.tog.on{background:#26303a;color:#9ee0c4;border-color:#3d5a52}
.keys p{margin:0;color:#7d8596;font-size:11px;line-height:1.5}
.stage{position:relative;margin-left:%[4]dpx;padding:%[5]dpx %[6]dpx %[7]dpx;min-height:100vh}
.status{position:fixed;left:0;right:0;bottom:0;height:%[3]dpx;z-index:20;display:flex;align-items:center;justify-content:space-between;gap:14px;padding:0 18px;background:#14171d;border-top:1px solid #262a33;font-size:11px;color:#8b93a4}
.check{font-weight:bold;color:#9ee0c4}
.check.bad{color:#ff8a7a}
.pager{position:fixed;left:%[4]dpx;right:0;bottom:%[3]dpx;z-index:15;display:flex;align-items:center;justify-content:center;gap:6px;height:52px;background:#14171d;border-top:1px solid #262a33}
.pager button{height:32px;min-width:34px}
.pager .pnum.on{background:#e0a458;color:#1a1308;border-color:#e0a458;font-weight:bold}
.pager .pgap{color:#7d8596;padding:0 4px}
.pager .pback{margin-left:10px;color:#9ee0c4}
`, chromeFont, topbarPx, statusPx, railPx, topbarPx+stagePad, stagePad, statusPx+stagePad)
}

// sheetCSS frames the reading sheet inside the stage, and applies the
// Details toggles over any edition.
func sheetCSS() string {
	return fmt.Sprintf(`
.press{width:var(--measure,760px);max-width:100%%;margin:0 auto}
.press.mode-pages{box-shadow:0 14px 36px rgba(0,0,0,.45);border-radius:3px;overflow:hidden}
.press .sheet{padding:34px 44px 22px}
.press.mode-pages .sheet{height:%[1]dpx}
.press.mode-pages .flow{height:%[2]dpx;overflow:hidden}
.press .folio{display:flex;justify-content:space-between;margin-top:14px;font-size:11px;letter-spacing:.08em;text-transform:uppercase;opacity:.7}
.press p.cont{text-indent:0}
.press.no-shape .fig.round{shape-outside:none !important}
.press.no-rule .flow{column-rule:none !important}
.press.no-hyph .flow{hyphens:none !important}
.press.no-drop .dc{float:none !important;font-size:inherit !important;line-height:inherit !important;padding:0 !important;color:inherit !important;font-family:inherit !important}
`, PageFlowPx+120, PageFlowPx)
}
