//go:build !js

package main

import (
	"fmt"
	"math"
	"strings"
)

// dayPhase reports the phase for hour (0-23 local) given sunrise and
// sunset in minutes after midnight. Assumes sunrise+30 < sunset-30.
func dayPhase(hour, sunrise, sunset int) string {
	t := hour * 60
	switch {
	case t < sunrise-30 || t > sunset+30:
		return "night"
	case t <= sunrise+30:
		return "dawn"
	case t >= sunset-30:
		return "dusk"
	default:
		return "day"
	}
}

// sunElevation returns sin(pi*frac) clamped to [-1,1], where frac is
// progress from sunrise to sunset. It is negative below the horizon.
func sunElevation(hour, sunrise, sunset int) float64 {
	if sunset <= sunrise {
		return 0
	}
	t := hour * 60
	frac := float64(t-sunrise) / float64(sunset-sunrise)
	e := math.Sin(math.Pi * frac)
	if e < -1 {
		return -1
	}
	if e > 1 {
		return 1
	}
	return e
}

// moonPhaseIndex returns a deterministic phase index (0-7) from an
// absolute hour count over a 708-hour (29.5 day) cycle.
func moonPhaseIndex(hour int) int {
	total := ((hour % 708) + 708) % 708
	idx := total * 8 / 708
	if idx < 0 {
		idx = 0
	}
	if idx > 7 {
		idx = 7
	}
	return idx
}

// moonPhaseName returns a deterministic phase name from an absolute hour
// count over a 708-hour (29.5 day) cycle.
func moonPhaseName(hour int) string {
	names := [...]string{"New", "Waxing Crescent", "First Quarter", "Waxing Gibbous", "Full", "Waning Gibbous", "Last Quarter", "Waning Crescent"}
	return names[moonPhaseIndex(hour)]
}

// moonPosition computes the moon's (leftPct, topPct) along its night arc from
// sunset (left, 10%) through midnight zenith (center, 50%) to sunrise (right, 90%).
func moonPosition(hour, sunrise, sunset int) (leftPct, topPct float64) {
	return moonPositionMinutes(float64(normalizeHour(hour)*60), sunrise, sunset)
}

func moonPositionMinutes(tMin float64, sunrise, sunset int) (leftPct, topPct float64) {
	nightLen := float64((1440 - sunset) + sunrise)
	if nightLen <= 0 {
		return 50, 22
	}
	var elapsed float64
	if tMin >= float64(sunset) {
		elapsed = tMin - float64(sunset)
	} else {
		elapsed = float64(1440-sunset) + tMin
	}
	frac := elapsed / nightLen
	if frac < 0 {
		frac = 0
	} else if frac > 1 {
		frac = 1
	}
	elev := math.Sin(math.Pi * frac)
	leftPct = 10 + 80*frac
	topPct = 56 - 38*elev
	return leftPct, topPct
}

func sunPositionMinutes(tMin float64, sunrise, sunset int) (leftPct, topPct float64) {
	frac := 0.5
	if sunset > sunrise {
		frac = (tMin - float64(sunrise)) / float64(sunset-sunrise)
	}
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	elev := math.Sin(math.Pi * frac)
	if elev < 0 {
		elev = 0
	}
	if elev > 1 {
		elev = 1
	}
	return 8 + 84*frac, 56 - 34*elev
}

func skyCSS(w *weather) string {
	_ = w
	return `
.sky{position:absolute;inset:0;overflow:hidden;z-index:0}
.sky-fade{position:absolute;inset:0;pointer-events:none;z-index:0;animation:sky-crossfade 1.4s ease-out forwards}
.sky-day{background:linear-gradient(#2f6fd0,#87ceeb)}
.sky-dawn{background:linear-gradient(#2b3a67,#fb865c)}
.sky-dusk{background:linear-gradient(#603784,#fb865c)}
.sky-night{background:linear-gradient(#050914,#101a33)}
.sun-track{position:absolute;top:0;left:0;right:0;height:144px;z-index:2;pointer-events:none}
.sun-track .sun{position:relative;width:56px;height:56px;margin:-28px 0 0 -28px;border-radius:50%;background:#ffd23e;border:3px solid #fff3c4;box-shadow:0 0 18px rgba(255,210,62,.85),0 0 44px rgba(255,171,54,.5)}
.stars{position:absolute;left:0;right:0;top:0;height:min(22vh,190px)}
.stars span{position:absolute;border-radius:50%;background:#fff}
.stars span.tw{animation:twinkle 3s ease-in-out infinite}
.shooting-star{position:absolute;top:38px;left:60%;width:110px;height:2px;border-radius:2px;background:linear-gradient(90deg,#fff,transparent);opacity:0;animation:shooting-star 7s linear infinite;animation-delay:-1.2s;animation-fill-mode:both}
@keyframes shooting-star{0%{transform:translate(0,0) rotate(-18deg);opacity:0}3%{transform:translate(-60px,19.5px) rotate(-18deg);opacity:1}12%{transform:translate(-220px,72px) rotate(-18deg);opacity:0}14%{transform:translate(-480px,160px) rotate(-18deg);opacity:0}100%{transform:translate(-480px,160px) rotate(-18deg);opacity:0}}
.moon-wrap{position:absolute;z-index:2;margin:-22px 0 0 -22px;display:flex;align-items:center;gap:8px;pointer-events:none}
.moon-enter{animation:moon-rise 1.5s ease-out forwards}
.moon-exit{animation:moon-set 1.8s ease-out forwards}
.stars-enter{animation:stars-fade-in 1.6s ease-out forwards}
.stars-exit{animation:stars-fade-out 1.6s ease-out forwards}
.sun-enter{animation:sun-rise 1.4s ease-out forwards}
.sun-exit{animation:sun-set 1.8s ease-out forwards}
.moon{position:relative;width:44px;height:44px;flex:none;border-radius:50%;background:#f5f3e6;overflow:hidden;box-shadow:0 0 18px rgba(245,243,230,.65),0 0 36px rgba(200,215,245,.32)}
.moon-shadow{position:absolute;inset:0;border-radius:50%;background:transparent;opacity:0;transform:translateX(var(--moon-shadow-x,0%))}
.moon-phase-0{--moon-shadow-x:0%}
.moon-phase-1{--moon-shadow-x:-66%}
.moon-phase-2{--moon-shadow-x:-50%}
.moon-phase-3{--moon-shadow-x:-24%}
.moon-phase-4{--moon-shadow-x:-110%}
.moon-phase-5{--moon-shadow-x:24%}
.moon-phase-6{--moon-shadow-x:50%}
.moon-phase-7{--moon-shadow-x:66%}
`
}

// nightStarsHTML renders 120 deterministic stars from a fixed-seed LCG.
func nightStarsHTML() string {
	var b strings.Builder
	b.WriteString(`<div class="stars">`)
	state := uint32(0x2545F491)
	next := func() uint32 {
		state = state*1664525 + 1013904223
		return state >> 8
	}
	for i := 0; i < 120; i++ {
		left := next() % 100
		top := next() % 95
		r := next() % 10
		size := 1
		if r >= 6 {
			size = 2
		}
		if r == 9 {
			size = 3
		}
		alpha := 0.45 + float64(next()%56)/100.0
		dur := 2.2 + float64(next()%281)/100.0
		delay := -float64(next()%401) / 100.0
		if i%3 == 0 {
			fmt.Fprintf(&b, `<span class="tw" style="left:%d%%;top:%d%%;width:%dpx;height:%dpx;background:rgba(255,255,255,%.2f);animation-duration:%.2fs;animation-delay:%.2fs"></span>`, left, top, size, size, alpha, dur, delay)
		} else {
			fmt.Fprintf(&b, `<span style="left:%d%%;top:%d%%;width:%dpx;height:%dpx;background:rgba(255,255,255,%.2f)"></span>`, left, top, size, size, alpha)
		}
	}
	b.WriteString(`</div>`)
	return b.String()
}

func lerpHex(a, b string, t float64) string {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	r1, g1, b1, ok1 := parseHex(a)
	r2, g2, b2, ok2 := parseHex(b)
	if !ok1 || !ok2 {
		return a
	}
	mix := func(x, y int) int {
		return int(math.Round(float64(x) + t*float64(y-x)))
	}
	return fmt.Sprintf("#%02x%02x%02x", mix(r1, r2), mix(g1, g2), mix(b1, b2))
}

// skyGradientForMinutes smoothly blends the sky gradient across dawn and dusk
// twilight windows while dragging the hourly slider continuously.
func skyGradientForMinutes(minFloat float64, sunrise, sunset int) (topHex, botHex string) {
	const (
		nightTop, nightBot = "#050914", "#101a33"
		dawnTop, dawnBot   = "#2b3a67", "#fb865c"
		dayTop, dayBot     = "#2f6fd0", "#87ceeb"
		duskTop, duskBot   = "#603784", "#fb865c"
	)
	sr := float64(sunrise)
	ss := float64(sunset)
	switch {
	case minFloat <= sr-60 || minFloat >= ss+60:
		return nightTop, nightBot
	case minFloat < sr:
		t := (minFloat - (sr - 60)) / 60.0
		return lerpHex(nightTop, dawnTop, t), lerpHex(nightBot, dawnBot, t)
	case minFloat < sr+60:
		t := (minFloat - sr) / 60.0
		return lerpHex(dawnTop, dayTop, t), lerpHex(dawnBot, dayBot, t)
	case minFloat <= ss-60:
		return dayTop, dayBot
	case minFloat < ss:
		t := (minFloat - (ss - 60)) / 60.0
		return lerpHex(dayTop, duskTop, t), lerpHex(dayBot, duskBot, t)
	default:
		t := (minFloat - ss) / 60.0
		return lerpHex(duskTop, nightTop, t), lerpHex(duskBot, nightBot, t)
	}
}

func skyHTML(w *weather) string {
	var f Forecast
	hour := 0
	if w != nil {
		f = w.forecast()
		hp := w.hourPoint()
		hour = hp.Hour
		nh := ((w.Hour % 24) + 24) % 24
		if len(f.Hours) == 0 || (hour == 0 && nh != 0) {
			hour = nh
		}
	}
	sunrise, sunset := f.City.Sunrise, f.City.Sunset
	phase := dayPhase(hour, sunrise, sunset)
	var b strings.Builder
	continuous := w != nil && (w.draggingSlider || w.tweenActive) && sunset > sunrise
	skyStyle := ""
	if continuous {
		minFloat := (w.sliderPct/100.0)*1440.0 - 30.0
		if minFloat < 0 {
			minFloat = 0
		}
		if minFloat > 1439 {
			minFloat = 1439
		}
		topHex, botHex := skyGradientForMinutes(minFloat, sunrise, sunset)
		skyStyle = fmt.Sprintf(` style="background:linear-gradient(%s,%s)"`, topHex, botHex)
	}
	fmt.Fprintf(&b, `<div class="sky sky-%s"%s>`, phase, skyStyle)
	if w != nil && !w.Reduced && !continuous && w.PrevSkyPhase != "" && w.PrevSkyPhase != phase {
		fmt.Fprintf(&b, `<div class="sky-fade sky-%s" data-epoch="%d"></div>`, w.PrevSkyPhase, w.AnimEpoch)
	}
	tMin := float64(hour * 60)
	if continuous {
		// Align column centers so hour h's center (h+0.5)/24 maps to exact h:00.
		tMin = (w.sliderPct/100.0)*1440.0 - 30.0
		if tMin < 0 {
			tMin = 0
		}
		if tMin > 1439 {
			tMin = 1439
		}
		sr := float64(sunrise)
		ss := float64(sunset)
		// Continuous sun & moon/stars fade across dawn and dusk while dragging:
		// Sun stays hidden until just before sunrise (sr-20 -> sr+25) and fades out after sunset (ss -> ss+75).
		// Moon & stars stay full until sr-35, fade out through sunrise (sr-35 -> sr+35), and fade in after sunset (ss -> ss+75).
		var sunAlpha, nightAlpha float64
		switch {
		case tMin >= sr+25 && tMin <= ss:
			sunAlpha = 1
		case tMin > sr-20 && tMin < sr+25:
			sunAlpha = (tMin - (sr - 20)) / 45.0
		case tMin > ss && tMin < ss+75:
			sunAlpha = 1 - (tMin-ss)/75.0
		}
		switch {
		case tMin <= sr-35 || tMin >= ss+75:
			nightAlpha = 1
		case tMin > sr-35 && tMin < sr+35:
			nightAlpha = 1 - (tMin-(sr-35))/70.0
		case tMin > ss && tMin < ss+75:
			nightAlpha = (tMin - ss) / 75.0
		}
		if nightAlpha > 0.02 {
			b.WriteString(strings.Replace(nightStarsHTML(), `<div class="stars">`, fmt.Sprintf(`<div class="stars" style="opacity:%.2f">`, nightAlpha), 1))
		}
		b.WriteString(`</div>`)
		if nightAlpha > 0.02 {
			mLeft, mTop := moonPositionMinutes(tMin, sunrise, sunset)
			fmt.Fprintf(&b, `<div class="moon-wrap" style="left:%.1f%%;top:%.1f%%;opacity:%.2f"><div class="moon moon-phase-%d" style="background:rgba(245,243,230,%.2f);box-shadow:0 0 18px rgba(245,243,230,%.2f)"><span class="moon-shadow"></span></div></div>`,
				mLeft, mTop, nightAlpha, moonPhaseIndex(hour), nightAlpha, 0.65*nightAlpha)
		}
		if sunAlpha > 0.02 {
			left, top := sunPositionMinutes(tMin, sunrise, sunset)
			top += (1 - sunAlpha) * 6.0
			fmt.Fprintf(&b, `<div class="sun-track"><div class="sun" style="left:%.1f%%;top:%.1f%%;opacity:%.2f;background:rgba(255,210,62,%.2f);border-color:rgba(255,243,196,%.2f);box-shadow:0 0 18px rgba(255,210,62,%.2f),0 0 44px rgba(255,171,54,%.2f)"></div></div>`,
				left, top, sunAlpha, sunAlpha, sunAlpha, 0.85*sunAlpha, 0.50*sunAlpha)
		}
		return b.String()
	}
	if phase == "night" {
		enterNight := w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase != "" && w.PrevSkyPhase != "night"
		if enterNight {
			b.WriteString(strings.Replace(nightStarsHTML(), `<div class="stars">`, `<div class="stars stars-enter">`, 1))
		} else {
			b.WriteString(nightStarsHTML())
		}
		b.WriteString(`<div id="shooting-star-0" class="shooting-star" style="top:30px;left:62%;animation-duration:7s;animation-delay:-2.2s"></div><div id="shooting-star-1" class="shooting-star" style="top:64px;left:38%;animation-duration:11s;animation-delay:-6.8s"></div><div id="shooting-star-2" class="shooting-star" style="top:52px;left:78%;animation-duration:9s;animation-delay:-7.6s"></div>`)
	} else if w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase == "night" {
		// Slowly fade out the departing stars from their pre-dawn position.
		b.WriteString(strings.Replace(nightStarsHTML(), `<div class="stars">`, `<div class="stars stars-exit">`, 1))
	}
	b.WriteString(`</div>`)
	if phase == "night" {
		enterNight := w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase != "" && w.PrevSkyPhase != "night"
		moonCls := "moon-wrap"
		if enterNight {
			moonCls = "moon-wrap moon-enter"
		} else if w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase == "night" && ((w.HasPrevTime && math.Abs(float64(hour*60)-w.PrevTimeMin) > 0.5) || w.PrevHour != hour) {
			moonCls = "moon-wrap moon-glide"
		}
		mLeft, mTop := moonPositionMinutes(tMin, sunrise, sunset)
		fmt.Fprintf(&b, `<div class="%s" style="left:%.1f%%;top:%.1f%%"><div class="moon moon-phase-%d"><span class="moon-shadow"></span></div></div>`, moonCls, mLeft, mTop, moonPhaseIndex(hour))
	} else if w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase == "night" {
		// Slowly fade out the departing moon from its pre-dawn position.
		mLeft, mTop := moonPosition(w.PrevHour, sunrise, sunset)
		fmt.Fprintf(&b, `<div class="moon-wrap moon-exit" style="left:%.1f%%;top:%.1f%%"><div class="moon moon-phase-%d"><span class="moon-shadow"></span></div></div>`, mLeft, mTop, moonPhaseIndex(w.PrevHour))
	}
	if phase != "night" {
		left, top := sunPositionMinutes(tMin, sunrise, sunset)
		sunCls := "sun"
		if w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase == "night" {
			sunCls = "sun sun-enter"
		} else if w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase != "" && w.PrevSkyPhase != "night" && ((w.HasPrevTime && math.Abs(float64(hour*60)-w.PrevTimeMin) > 0.5) || w.PrevHour != hour) {
			sunCls = "sun sun-glide"
		}
		fmt.Fprintf(&b, `<div class="sun-track"><div class="%s" style="left:%.1f%%;top:%.1f%%"></div></div>`, sunCls, left, top)
	} else if w != nil && !w.Reduced && !w.draggingSlider && w.PrevSkyPhase != "" && w.PrevSkyPhase != "night" {
		// Slowly fade out the setting sun from its pre-night position (e.g. 18:00 -> 19:00).
		left, top := sunPositionMinutes(float64(w.PrevHour*60), sunrise, sunset)
		fmt.Fprintf(&b, `<div class="sun-track"><div class="sun sun-exit" style="left:%.1f%%;top:%.1f%%"></div></div>`, left, top)
	}
	return b.String()
}
