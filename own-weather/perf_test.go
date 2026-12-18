//go:build !js

package main

import "testing"

func BenchmarkWeatherIdle(b *testing.B) {
	w, err := newWeather()
	if err != nil {
		b.Fatal(err)
	}
	w.Reduced = true
	w.Playing = false
	if err := w.page.Redraw(b.Context()); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Force a full rerender each iteration; a bare Redraw is a dirty-noop.
		w.page.SetData(w)
		if err := w.page.Redraw(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWeatherAnimation(b *testing.B) {
	w, err := newWeather()
	if err != nil {
		b.Fatal(err)
	}
	w.Reduced = false
	w.Playing = true
	if err := w.page.Redraw(b.Context()); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Force a full rerender each iteration; a bare Redraw is a dirty-noop.
		w.page.SetData(w)
		if err := w.page.Redraw(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}
