package main

import (
	"fmt"
	"sync"
)

// chromeFont is the interface face: a neutral offline sans serif. The reading sheet never inherits it.
const chromeFont = `"Liberation Sans", sans-serif`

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
html,body{margin:0;padding:0;background:#e9e7e1;min-height:100vh}
body{font:13px %[1]s;color:#242724}
.app{position:relative;min-height:100vh}
.topbar{position:fixed;left:0;right:0;top:0;height:%[2]dpx;z-index:20;display:flex;align-items:center;gap:14px;padding:0 18px;background:#171d1c}
.brand{display:flex;align-items:baseline;flex:none}
.logo,.logo2{font:28px "DM Serif",Georgia,serif;color:#fffcf1}
.logo2{color:#ffae87}
button{font:13px %[1]s;color:#282d29;cursor:pointer;border:none;background:transparent;border-radius:3px;padding:0 8px;height:30px;line-height:30px;text-align:center;white-space:nowrap}
button:hover{background:#deded5}
button:focus-visible{outline:2px solid #bd6035}
.editions{flex:1;display:flex;justify-content:center;gap:2px;min-width:0}
.chip{border-radius:0;height:60px;line-height:58px;color:#d3d7d2;padding:0 7px;border-bottom:3px solid transparent}
.chip:hover,.segb:hover{color:white;background:#28312f}
.chip.on{color:#ffba99;border-bottom-color:#ff996e}
.seg{display:flex;flex:none;background:#2b3330;padding:3px;border-radius:4px}
.segb{height:26px;line-height:26px;color:#ced2cf;padding:0 9px}
.segb.on{background:#f6f3ec;color:#171d1c;font-weight:bold}
.focus{color:#ffd3bd;border:1px solid #a77259;min-width:66px;line-height:28px}
.focus:hover{background:#49372d}
.rail{position:fixed;left:0;top:%[2]dpx;bottom:%[3]dpx;width:%[4]dpx;z-index:10;padding:4px 16px 20px;background:#f9f8f4;border-right:1px solid #d1d2ca;overflow-y:auto}
.card{padding:11px 0;border-bottom:1px solid #d9d9d0}
.eyebrow{margin:0 0 9px;font-size:10px;letter-spacing:1.6px;text-transform:uppercase;color:#61685f;font-weight:bold}
.ed-card{padding-top:14px}
.ed-card .eyebrow{color:#994323}
.edname{margin:0;font:24px "DM Serif",Georgia,serif;line-height:1.13;color:#172421}
.themes{display:flex;gap:5px}
.tdot{flex:1;padding:0;font-size:11px;border:1px solid #cccac3;line-height:28px}
.t-light{background:#fff}
.t-dark{background:#202529;color:#fff}
.t-sepia{background:#ead8b9}
.t-paper{background:#f6f0e4}
.tdot.t-dark:hover{background:#303633}
.tdot:hover,.tdot.on{outline:2px solid #ba5934;outline-offset:1px}
.row{display:flex;align-items:center;gap:4px;height:32px}
.lab{width:63px;flex:none;color:#414940;font-size:12px}
.val{flex:1;text-align:center;color:#161c18;font-weight:bold;font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mini{width:26px;height:26px;line-height:24px;padding:0;font-size:16px;background:#eeeee8;border:1px solid #dedfd8}
.mini:hover{background:#d6ddd6}
.toggles{display:flex;flex-wrap:wrap;gap:6px}
.tog{width:111px;font-size:11px;color:#505751;border:1px solid #cecec7;line-height:28px}
.tog.on{background:#dce8df;color:#204c3e;border-color:#abc6b5;font-weight:bold}
.tog.on:hover{background:#c5ddcd}
.keys{border:none}
.keys p{margin:0 0 5px;color:#636a63;font-size:11px;line-height:1.5}
.stage{position:relative;margin-left:%[4]dpx;padding:%[5]dpx %[6]dpx %[7]dpx;min-height:100vh}
.status{position:fixed;left:0;right:0;bottom:0;height:%[3]dpx;z-index:20;display:flex;align-items:center;justify-content:space-between;gap:12px;padding:0 16px;background:#171d1c;color:#d9ddd8;font-size:11px}
.check{color:#abd8be}
.check.bad{color:#ff997f}
.pager{position:fixed;left:%[4]dpx;right:0;bottom:%[3]dpx;z-index:15;display:flex;align-items:center;justify-content:center;gap:6px;height:50px;background:#f9f8f4;border-top:1px solid #cccac3}
.pager button{height:32px;min-width:32px}
.pager .pnum.on{background:#19382f;color:#fff}
.pager .pgap{color:#595f5a;padding:0 4px}
.pager .pback{margin-left:10px;color:#914326}
`, chromeFont, topbarPx, statusPx, railPx, topbarPx+stagePad, stagePad, statusPx+stagePad)
}

// sheetCSS frames the reading sheet inside the stage, and applies the
// Details toggles over any edition.
func sheetCSS() string {
	return fmt.Sprintf(`
.press{width:var(--measure,760px);max-width:100%%;margin:0 auto}
.press.mode-pages{margin-bottom:52px}
.press[lang="en"] .continuous{column-count:1}
.press .columns{display:flex;align-items:flex-start;gap:var(--gap)}
.press .column{flex:1;min-width:0}
.press .column+.column{border-left:1px solid var(--rule);padding-left:calc(var(--gap) / 2);margin-left:calc(var(--gap) / -2)}
.press.no-rule .column+.column{border:none}
.press .flow .fig.round .art-bay{background-image:url("penhallow.svg");background-size:cover;background-position:35%% center}
.press .panorama{display:block;width:100%%;height:auto;margin:0 0 22px}
.press .flow.opening{column-count:1;column-rule:none;text-align:left;margin:0 0 20px;padding-bottom:18px;border-bottom:1px solid var(--rule)}
.press.mode-scroll.ed-newspaper .masthead{text-align:left;border:0;padding:0;margin-bottom:20px}
.press.mode-scroll.ed-newspaper .kicker{border:0;letter-spacing:.2em;padding:0}
.press.mode-scroll.ed-newspaper .headline{font-size:var(--news-title,2.65em);margin:.18em 0}
.press.mode-scroll.ed-newspaper .deck{margin:0;max-width:35em;font-size:1.15em}
.press.mode-scroll.ed-newspaper .byline{border:0;margin:12px 0 0;padding:0;letter-spacing:.13em}
.press.mode-scroll.ed-fashion .deck{width:auto}
.press.mode-scroll.ed-fashion .headline{font-size:3.4em}
.press .sheet{padding:34px 44px 22px}
.press.mode-pages .sheet{min-height:%[1]dpx}
.press.mode-pages .flow{min-height:%[2]dpx}
.press .folio{display:flex;justify-content:space-between;margin-top:14px;font-size:11px;letter-spacing:.08em;text-transform:uppercase;opacity:.7}
.press p.cont{text-indent:0}
.press.no-shape .fig.round{shape-outside:none !important}
.press.no-rule .flow{column-rule:none !important}
.press.no-hyph .flow{hyphens:none !important}
.press.no-drop .dc{float:none !important;font-size:inherit !important;line-height:inherit !important;padding:0 !important;color:inherit !important;font-family:inherit !important}
`, PageFlowPx+120, PageFlowPx)
}

func (p *press) readerCSS() string {
	css := chromeCSS() + artCSS() + p.edition().CSS + p.theme().CSS + sheetCSS()
	if p.theme().ID == "dark" {
		css += `
body,.app{background:#080b0f}
.rail,.pager{background:#11171f;border-color:#313943}
.card{border-color:#313943}
.edname,.val,.pager button{color:#f5ede2}
.lab,.eyebrow,.keys p{color:#c4cbd4}
.ed-card .eyebrow{color:#efb285}
.mini,.tog{background:#212933;border-color:#394450;color:#e5e9ed}
.tog.on{background:#21443e;color:#c9fbea}
.mini:hover,.tog:hover,.pager button:hover{background:#364651}`
	}
	if p.Focus {
		css += ".rail,.status{display:none}.stage{margin-left:0}.pager{left:0;bottom:0}"
	}

	return css
}
