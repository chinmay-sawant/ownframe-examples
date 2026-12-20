//go:build !js

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

func mustWeather(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func weatherBox(t *testing.T, w *weather, id string) ownframe.Box {
	t.Helper()
	b, ok := w.page.BoxByID(id)
	if !ok {
		t.Fatal("missing box", id)
	}
	return b
}

func clickWeather(t *testing.T, w *weather, id string) {
	t.Helper()
	b := weatherBox(t, w, id)
	mustWeather(t, w.page.Click(t.Context(), b.X+b.W/2, b.Y+b.H/2))
}

func clickSidebar(t *testing.T, w *weather, id string) {
	t.Helper()
	if !w.SidebarOpen {
		clickWeather(t, w, "sidebar-toggle")
		mustWeather(t, w.page.Redraw(t.Context()))
	}
	clickWeather(t, w, id)
	mustWeather(t, w.page.Redraw(t.Context()))
}

func TestWeatherApp(t *testing.T) {
	w, err := newWeather()
	mustWeather(t, err)
	mustWeather(t, w.page.Redraw(t.Context()))
	if w.forecast().City.Name != "Pune" {
		t.Fatal("expected Pune at startup, got", w.forecast().City.Name)
	}
	if w.Hour != 18 || w.Unit != "C" {
		t.Fatalf("defaults Hour=%d Unit=%s, want 18/C", w.Hour, w.Unit)
	}
	if path := os.Getenv("OWN_WEATHER_PREVIEW"); path != "" {
		// The caller explicitly supplies this test artifact path.
		// #nosec G703
		if err := os.WriteFile(path, w.page.Probe().PNG(), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// City switch to London keeps the hour; unit switch to F (via sidebar).
	clickSidebar(t, w, "city-1")
	if w.CityIdx != 1 || w.Hour != 18 {
		t.Fatalf("after city-1 CityIdx=%d Hour=%d, want 1/18", w.CityIdx, w.Hour)
	}
	clickSidebar(t, w, "unit")
	if w.Unit != "F" {
		t.Fatal("unit button did not switch to F, got", w.Unit)
	}
	clickWeather(t, w, "sidebar-close")
	mustWeather(t, w.page.Redraw(t.Context()))

	// Hour strip button and keyboard rollover.
	clickWeather(t, w, "hour-5")
	if w.Hour != 5 {
		t.Fatal("hour-5 click Hour=", w.Hour)
	}
	mustWeather(t, w.page.Redraw(t.Context()))
	mustWeather(t, w.page.Edit().KeyDown(t.Context(), "left"))
	if w.Hour != 4 {
		t.Fatal("left key Hour=", w.Hour)
	}
	mustWeather(t, w.page.Edit().KeyDown(t.Context(), "home"))
	if w.Hour != 0 {
		t.Fatal("home key Hour=", w.Hour)
	}
	mustWeather(t, w.page.Edit().KeyDown(t.Context(), "left"))
	if w.Hour != 23 {
		t.Fatal("midnight rollover Hour=", w.Hour)
	}

	// Reduced motion stops playback; play button stays inert while reduced.
	clickSidebar(t, w, "reduced")
	if !w.Reduced || w.Playing {
		t.Fatalf("reduced Reduced=%v Playing=%v, want true/false", w.Reduced, w.Playing)
	}
	clickSidebar(t, w, "play")
	if w.Playing {
		t.Fatal("play while reduced started playback")
	}
	epoch := w.AnimEpoch
	clickSidebar(t, w, "reduced")
	if w.Reduced || w.AnimEpoch <= epoch {
		t.Fatalf("un-reduce Reduced=%v epoch %d->%d", w.Reduced, epoch, w.AnimEpoch)
	}

	// Offline city badge.
	clickSidebar(t, w, "city-2")
	if got := w.dataBadge(); got[:7] != "Offline" {
		t.Fatal("expected offline badge, got", got)
	}
	mustWeather(t, w.page.Redraw(t.Context()))
	if d := w.page.Probe().Display(); d == nil || len(d.Ops) == 0 {
		t.Fatal("display has no retained draw operations after redraw")
	}
}

func TestNoBitmapFallbackAndCleanMotion(t *testing.T) {
	w, err := newWeather()
	mustWeather(t, err)

	checkScene := func(label string) {
		t.Helper()
		mustWeather(t, w.page.Redraw(t.Context()))
		if d := w.page.Probe().Display(); d == nil || len(d.Ops) == 0 {
			t.Fatalf("%s: fell back to bitmap (Display() is nil or empty)", label)
		}
		if err := w.page.Testing().Tick(t.Context()); err != nil {
			t.Fatalf("%s: tick failed: %v", label, err)
		}
		if mo := w.page.Probe().Motion(); mo.LastError != "" || mo.RestampError != "" {
			t.Fatalf("%s: motion errors: LastError=%q RestampError=%q", label, mo.LastError, mo.RestampError)
		} else if len(mo.Gaps) > 0 {
			t.Logf("%s: motion bound=%d active=%d gaps=%+v", label, mo.Bound, mo.Active, mo.Gaps)
		}
	}

	// 1. Rain scene (Pune hour 18 default).
	checkScene("pune-rain-18")

	// 2. Night scene with shooting stars (Pune hour 0), then toggle cities/hours.
	clickWeather(t, w, "hour-0")
	checkScene("pune-night-0")
	clickSidebar(t, w, "city-1")
	checkScene("london-rain-night-0")
	clickWeather(t, w, "hour-12")
	checkScene("london-day-12")
	clickSidebar(t, w, "city-0")
	clickWeather(t, w, "hour-22")
	checkScene("pune-night-22")
	clickSidebar(t, w, "city-2")
	clickWeather(t, w, "hour-18")
	checkScene("reykjavik-snow-night-18")

	// 3. Global 2D AQI Map view via sliding sidebar.
	clickWeather(t, w, "sidebar-toggle")
	checkScene("sidebar-open-weather")
	clickWeather(t, w, "sb-view-aqi")
	checkScene("global-aqi-map")

	// 4. Sliding sidebar open over AQI view and back to weather view.
	clickWeather(t, w, "sidebar-toggle")
	checkScene("sidebar-open-aqi")
	clickWeather(t, w, "sb-view-weather")
	checkScene("weather-after-sidebar")
}

func TestStaticHeaderPositionsAcrossCitiesAndHours(t *testing.T) {
	w, err := newWeather()
	mustWeather(t, err)
	mustWeather(t, w.page.Redraw(t.Context()))

	baseTitle := weatherBox(t, w, "city-title")
	baseForecast := weatherBox(t, w, "forecast-pill")
	baseBadge := weatherBox(t, w, "badge-pill")

	for _, id := range []string{"city-1", "city-2", "hour-0", "hour-12", "city-0", "hour-18"} {
		if strings.HasPrefix(id, "city-") {
			clickSidebar(t, w, id)
		} else {
			clickWeather(t, w, id)
			mustWeather(t, w.page.Redraw(t.Context()))
		}
		ct := weatherBox(t, w, "city-title")
		fp := weatherBox(t, w, "forecast-pill")
		bp := weatherBox(t, w, "badge-pill")
		if ct.X != baseTitle.X || ct.Y != baseTitle.Y {
			t.Fatalf("after %s: city-title shifted from (%.1f,%.1f) to (%.1f,%.1f)", id, baseTitle.X, baseTitle.Y, ct.X, ct.Y)
		}
		if fp.X != baseForecast.X || fp.Y != baseForecast.Y {
			t.Fatalf("after %s: forecast-pill shifted from (%.1f,%.1f) to (%.1f,%.1f)", id, baseForecast.X, baseForecast.Y, fp.X, fp.Y)
		}
		if bp.X != baseBadge.X || bp.Y != baseBadge.Y {
			t.Fatalf("after %s: badge-pill shifted from (%.1f,%.1f) to (%.1f,%.1f)", id, baseBadge.X, baseBadge.Y, bp.X, bp.Y)
		}
	}
}

func TestHourClickStartsSmoothTween(t *testing.T) {
	w, err := newWeather()
	mustWeather(t, err)
	mustWeather(t, w.page.Redraw(t.Context()))

	// Click hour-7 from default hour-18: should activate tween starting at hour-18 pct.
	startPct := w.hourPct(18)
	clickWeather(t, w, "hour-7")
	if w.Hour != 7 {
		t.Fatalf("after hour-7 click Hour=%d, want 7", w.Hour)
	}
	if !w.tweenActive {
		t.Fatal("after hour-7 click tweenActive=false, want true")
	}
	if w.tweenFrom != startPct || w.sliderPct != startPct {
		t.Fatalf("tween did not start at previous hour 18 pct: got from=%.2f sliderPct=%.2f want %.2f", w.tweenFrom, w.sliderPct, startPct)
	}
}

func TestAppZoomCtrlKeysWheelAndReset(t *testing.T) {
	w, err := newWeather()
	mustWeather(t, err)
	mustWeather(t, w.page.Redraw(t.Context()))

	// Ctrl+= zooms in via separate modifier KeyDown + KeyDown("equal").
	mustWeather(t, w.page.Edit().KeyDown(t.Context(), "control"))
	mustWeather(t, w.page.Edit().KeyDown(t.Context(), "equal"))
	if w.appZoomPct() != 110 {
		t.Fatalf("after Ctrl+= AppZoom=%d, want 110", w.appZoomPct())
	}

	// Ctrl+wheel up zooms in again to 120%.
	handled, err := w.wheel(t.Context(), 100, 100, 0, 1)
	if err != nil || !handled || w.appZoomPct() != 120 {
		t.Fatalf("after Ctrl+wheel AppZoom=%d handled=%v err=%v, want 120/true/nil", w.appZoomPct(), handled, err)
	}
	mustWeather(t, w.page.Edit().KeyUp(t.Context(), "control"))

	// Clicking #reset-zoom resets cleanly back to 100%.
	mustWeather(t, w.page.Redraw(t.Context()))
	clickWeather(t, w, "reset-zoom")
	if w.appZoomPct() != 100 {
		t.Fatalf("after #reset-zoom click AppZoom=%d, want 100", w.appZoomPct())
	}
}

func TestSlidingSidebarAndGlobalAQIMap(t *testing.T) {
	w, err := newWeather()
	mustWeather(t, err)
	mustWeather(t, w.page.Redraw(t.Context()))

	if w.SidebarOpen {
		t.Fatal("sidebar should start closed")
	}
	sbClosed := weatherBox(t, w, "sidebar")
	if sbClosed.X >= 0 {
		t.Fatalf("closed sidebar X=%.1f, want off-screen (< 0)", sbClosed.X)
	}

	// Open sliding sidebar.
	clickWeather(t, w, "sidebar-toggle")
	mustWeather(t, w.page.Redraw(t.Context()))
	if !w.SidebarOpen {
		t.Fatal("sidebar did not open on toggle")
	}
	if path := os.Getenv("OWN_WEATHER_SIDEBAR_PREVIEW"); path != "" {
		// #nosec G703
		if err := os.WriteFile(path, w.page.Probe().PNG(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sbOpen := weatherBox(t, w, "sidebar")
	if sbOpen.X != 0 {
		t.Fatalf("open sidebar X=%.1f, want 0", sbOpen.X)
	}

	// Switch to Global 2D AQI Map via sidebar.
	clickWeather(t, w, "sb-view-aqi")
	mustWeather(t, w.page.Redraw(t.Context()))
	if w.View != "aqi" || w.SidebarOpen {
		t.Fatalf("after sb-view-aqi: View=%q SidebarOpen=%v, want aqi/false", w.View, w.SidebarOpen)
	}
	if path := os.Getenv("OWN_WEATHER_AQI_PREVIEW"); path != "" {
		// #nosec G703
		if err := os.WriteFile(path, w.page.Probe().PNG(), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Click Cairo vs Pune on the 2D map — inspector width must never shift.
	inspPune := weatherBox(t, w, "aqi-inspector")
	clickWeather(t, w, "aqi-city-cairo")
	mustWeather(t, w.page.Redraw(t.Context()))
	if w.SelectedAQI != "cairo" {
		t.Fatalf("SelectedAQI = %q, want cairo", w.SelectedAQI)
	}
	inspCairo := weatherBox(t, w, "aqi-inspector")
	if inspCairo.W != inspPune.W || inspCairo.X != inspPune.X {
		t.Fatalf("aqi-inspector shifted between Pune (X=%.1f W=%.1f) and Cairo (X=%.1f W=%.1f)", inspPune.X, inspPune.W, inspCairo.X, inspCairo.W)
	}

	// Click Tokyo on the 2D map.
	clickWeather(t, w, "aqi-city-tokyo")
	mustWeather(t, w.page.Redraw(t.Context()))
	if w.SelectedAQI != "tokyo" {
		t.Fatalf("SelectedAQI = %q, want tokyo", w.SelectedAQI)
	}

	// Click London on the 2D map and jump to its forecast.
	clickWeather(t, w, "aqi-city-london")
	mustWeather(t, w.page.Redraw(t.Context()))
	if w.SelectedAQI != "london" {
		t.Fatalf("SelectedAQI = %q, want london", w.SelectedAQI)
	}
	clickWeather(t, w, "aqi-open-forecast")
	mustWeather(t, w.page.Redraw(t.Context()))
	if w.View != "weather" || w.CityIdx != 1 {
		t.Fatalf("after aqi-open-forecast: View=%q CityIdx=%d, want weather/1", w.View, w.CityIdx)
	}

	// Hour slider dragStart -> press -> incremental dragMove -> dragEnd (matching OwnFrame's gesture lifecycle).
	track := weatherBox(t, w, "hour-slider")
	if started, err := w.dragStart(t.Context(), track); err != nil || !started {
		t.Fatalf("slider dragStart failed: started=%v err=%v", started, err)
	}
	if consumed, err := w.press(t.Context(), track, track.X+track.W*0.52, track.Y+track.H/2); err != nil || consumed {
		t.Fatalf("slider press failed: consumed=%v err=%v", consumed, err)
	}
	if w.Hour != 12 {
		t.Fatalf("slider press at 52%% gave Hour=%d, want 12", w.Hour)
	}
	// Two incremental drag steps of +12.5% each = +25% (+6 hours -> 18).
	if err := w.dragMove(t.Context(), track.W*0.125, 0); err != nil {
		t.Fatal(err)
	}
	if err := w.dragMove(t.Context(), track.W*0.125, 0); err != nil {
		t.Fatal(err)
	}
	if w.Hour != 18 {
		t.Fatalf("slider incremental dragMove +25%% gave Hour=%d, want 18", w.Hour)
	}
	if err := w.dragEnd(t.Context()); err != nil {
		t.Fatal(err)
	}
}
