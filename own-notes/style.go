//go:build !js

package main

const pageHTML = `<!DOCTYPE html><html><head><style>` + css + wsCSS + `</style></head><body>{{.HTML}}</body></html>`

const css = `
body{margin:0;overflow:hidden;user-select:none;background:#f0f0f0;color:#1b1b1b;font-family:sans-serif}
div{box-sizing:border-box}
.app{position:relative}
.app div{position:absolute;white-space:pre}
.menubar{background:#fff}
.mname{text-align:center;cursor:default}
.mname.open{background:#cce4f7}
.side{background:#fff;border-right:1px solid #c8c8c8}
.shead{background:#e4e4e4;padding-left:10px;font-weight:bold;border-bottom:1px solid #c8c8c8}
.tabs{background:#dcdcdc;border-bottom:1px solid #b5b5b5}
.tab{background:#cfcfcf;border:1px solid #b5b5b5;cursor:default;color:#444}
.tname{overflow:hidden}
.tarrow{text-align:center;cursor:default;background:#e1e1e1;border:1px solid #adadad}
.tarrow.off{color:#a8a8a8}
.tab.on{background:#fff;border-top:3px solid #f5a623;color:#000}
.tab.dirty{color:#b00020}
.x{text-align:center;cursor:default;color:#777}
.x:hover{background:#e04343;color:#fff}
.editor{background:#fff;font-family:monospace;cursor:text}
.gutter{cursor:default;background:#e8e8e8;border-right:1px solid #d0d0d0}
.num{pointer-events:none;text-align:right;color:#7a7a7a}
.current{background:#e8e8ff}
.found{background:#ffe58a}
.selection{background:#add6ff}
.caret{background:#5b2be0}
.thumb{background:#c1c1c1}
.p{color:#000}
.k{color:#0000ff;font-weight:bold}
.s{color:#808080}
.c{color:#008000}
.n{color:#ff8000}
.h{color:#800080;font-weight:bold}
.t{color:#0000ff}
.a{color:#e00000}
.r{color:#8000ff}
.l{color:#800000;font-weight:bold}
.e{color:#d00000;font-weight:bold}
.w{color:#b26b00;font-weight:bold}
.status{background:#f0f0f0;border-top:1px solid #c8c8c8}
.cell{top:0}
.drop{background:#fff;border:1px solid #a0a0a0;box-shadow:0 4px 12px rgba(0,0,0,.25)}
.mitem{cursor:default}
.mitem:hover{background:#cce4f7}
.msep{background:#d4d4d4}
.mitem.off:hover{background:#fff}
.app div.mlabel.off,.app div.mkey.off{color:#a0a0a0}
.mlabel,.mkey{pointer-events:none}
.mkey{color:#666}
.plist{background:#fff;border:1px solid #adadad}
.shade{background:rgba(0,0,0,.18)}
.dialog{background:#f0f0f0;border:1px solid #6a6a6a;box-shadow:0 6px 24px rgba(0,0,0,.35)}
.dtitle{background:#fff;padding-left:14px;border-bottom:1px solid #c8c8c8}
.dclose{text-align:center;cursor:default}
.dclose:hover{background:#e04343;color:#fff}
.mono{font-family:monospace}
.btn{text-align:center;background:#e1e1e1;border:1px solid #adadad;cursor:default}
.btn:hover{background:#cce4f7;border:1px solid #0078d7}
.btn.primary{border:2px solid #0078d7}
.check{background:#fff;border:1px solid #555;text-align:center}
.hit{cursor:default}
/* A class, because the engine lets its own input style beat a tag selector. */
.field{white-space:nowrap;overflow:hidden;display:block;box-sizing:border-box;margin:0;padding:0 6px;font-size:inherit;background:#fff;border:1px solid #8a8a8a;border-radius:0;outline:none}
.field:focus{outline:none;border-color:#0078d7}
`
