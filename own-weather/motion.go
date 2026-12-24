//go:build !js

package main

func (w *weather) setReduced(on bool) {
	w.Reduced = on
	if on {
		w.Playing = false
	}
	w.AnimEpoch++
}

func (w *weather) animationsEnabled() bool {
	return !w.Reduced
}

func (w *weather) onSceneChange() {
	w.AnimEpoch++
	if w.Reduced {
		w.Playing = false
	}
}

func motionCSS(w *weather) string {
	css := `
@keyframes rain-fall{from{transform:translateY(-12%)}to{transform:translateY(112%)}}
@keyframes rain-drop{0%{transform:translateY(-16px);opacity:0}10%{opacity:1}90%{opacity:1}100%{transform:translateY(168px);opacity:0}}
@keyframes stick-slip{0%{transform:translateY(-18px);opacity:0}6%{transform:translateY(4px);opacity:1}26%{transform:translateY(38px);opacity:1}34%{transform:translateY(40px);opacity:1}60%{transform:translateY(96px);opacity:1}68%{transform:translateY(98px);opacity:1}92%{transform:translateY(156px);opacity:1}100%{transform:translateY(170px);opacity:0}}
@keyframes stick-slip-alt{0%{transform:translateY(-18px);opacity:0}6%{transform:translateY(6px);opacity:1}36%{transform:translateY(62px);opacity:1}44%{transform:translateY(64px);opacity:1}74%{transform:translateY(122px);opacity:1}80%{transform:translateY(124px);opacity:1}94%{transform:translateY(158px);opacity:1}100%{transform:translateY(172px);opacity:0}}
@keyframes snow-drift{from{transform:translate(0,-5%);opacity:0}25%{opacity:1}50%{transform:translate(12px,55%)}to{transform:translate(0,105%);opacity:.7}}
@keyframes snow-drift2{from{transform:translate(0,-8%);opacity:0}30%{opacity:1}to{transform:translate(-18px,108%);opacity:.6}}
@keyframes snow-fall-a{from{transform:translate(0,-12px)}to{transform:translate(14px,172px)}}
@keyframes snow-fall-b{from{transform:translate(0,-12px)}to{transform:translate(-12px,172px)}}
@keyframes fog-slide{from{transform:translateX(-6%)}to{transform:translateX(6%)}}
@keyframes lightning-flash{0%,88%,100%{opacity:0}90%,94%{opacity:.85}}
@keyframes twinkle{0%,100%{opacity:.25}50%{opacity:1}}
@keyframes sky-crossfade{from{opacity:1}to{opacity:0}}
@keyframes moon-rise{from{transform:translateY(14px);opacity:0}to{transform:translateY(0);opacity:1}}
@keyframes moon-set{from{transform:translateY(0);opacity:1}to{transform:translateY(12px);opacity:0}}
@keyframes sun-rise{from{transform:translateY(14px);opacity:0}to{transform:translateY(0);opacity:1}}
@keyframes sun-set{from{transform:translateY(0);opacity:1}to{transform:translateY(12px);opacity:0}}
@keyframes stars-fade-in{from{opacity:0}to{opacity:1}}
@keyframes stars-fade-out{from{opacity:1}to{opacity:0}}
@keyframes clouds-fade-in{from{opacity:0}to{opacity:1}}
@keyframes clouds-fade-out{from{opacity:1}to{opacity:0}}
@keyframes sidebar-slide-in{from{transform:translateX(-280px)}to{transform:translateX(0)}}
@keyframes sidebar-slide-out{from{transform:translateX(0)}to{transform:translateX(-280px)}}
@keyframes aurora-sway{from{transform:translateX(-4%);opacity:.55}to{transform:translateX(4%);opacity:1}}
`
	// The open drawer dims the scene; holding it still keeps the slide smooth.
	if w.SidebarOpen {
		css += ".hero *{animation-play-state:paused!important}\n"
	}
	if w.Reduced {
		css += ".scene *{animation:none!important;transition:none!important}\n"
	} else if !w.Playing {
		css += ".hero *{animation-play-state:paused!important}\n.shooting-star{opacity:0!important;visibility:hidden!important}\n"
	}
	return css
}
