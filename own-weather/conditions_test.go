//go:build !js

package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestConditionLayers(t *testing.T) {
	tests := []struct {
		cond string
		want []string
	}{
		{cond: "clear", want: []string{}},
		{cond: "cloudy", want: []string{"clouds"}},
		{cond: "rain", want: []string{"clouds", "rain"}},
		{cond: "snow", want: []string{"clouds", "snow"}},
		{cond: "fog", want: []string{"fog"}},
		{cond: "storm", want: []string{"clouds", "storm", "lightning"}},
		{cond: "unknown", want: []string{}},
		{cond: "", want: []string{}},
	}
	for _, tt := range tests {
		got := conditionLayers(tt.cond)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("conditionLayers(%q) = %v, want %v", tt.cond, got, tt.want)
		}
	}
}

func TestConditionHTML(t *testing.T) {
	tests := []struct {
		name       string
		w          *weather
		want       []string
		wantAbsent []string
		wantEmpty  bool
	}{
		{
			name: "rain playing",
			w: &weather{
				Data:    []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "rain"}}}},
				Hour:    12,
				Playing: true,
			},
			want: []string{`class="layer clouds"`, `layer rain`},
		},
		{
			name: "rain uppercase playing",
			w: &weather{
				Data:    []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "Rain"}}}},
				Hour:    12,
				Playing: true,
			},
			want: []string{`class="layer clouds"`, `layer rain`},
		},
		{
			name: "storm playing not reduced",
			w: &weather{
				Data:    []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "storm"}}}},
				Hour:    12,
				Playing: true,
			},
			want: []string{`class="layer clouds"`, `layer storm`, `class="layer lightning"`},
		},
		{
			name: "storm reduced",
			w: &weather{
				Data:    []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "storm"}}}},
				Hour:    12,
				Playing: true,
				Reduced: true,
			},
			want:       []string{`class="layer clouds"`, `layer storm`},
			wantAbsent: []string{`class="layer lightning"`, "lightning"},
		},
		{
			name: "storm not playing",
			w: &weather{
				Data: []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "storm"}}}},
				Hour: 12,
			},
			want:       []string{`class="layer clouds"`, `layer storm`},
			wantAbsent: []string{`class="layer lightning"`, "lightning"},
		},
		{
			name: "fog",
			w: &weather{
				Data:    []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "fog"}}}},
				Hour:    12,
				Playing: true,
			},
			want:       []string{`layer fog`},
			wantAbsent: []string{"rain"},
		},
		{
			name: "clear",
			w: &weather{
				Data:    []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "clear"}}}},
				Hour:    12,
				Playing: true,
			},
			wantEmpty: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conditionHTML(tt.w)
			if tt.wantEmpty {
				if got != "" {
					t.Errorf("conditionHTML() = %q, want empty string", got)
				}
				return
			}
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("conditionHTML() = %q, missing %q", got, want)
				}
			}
			for _, absent := range tt.wantAbsent {
				if strings.Contains(got, absent) {
					t.Errorf("conditionHTML() = %q, unexpectedly contains %q", got, absent)
				}
			}
		})
	}
}

func TestConditionCSS(t *testing.T) {
	w := &weather{
		Data:    []Forecast{{City: City{Name: "Testville", TZ: "UTC"}, Hours: []HourPoint{{Hour: 12, Condition: "rain"}}}},
		Hour:    12,
		Playing: true,
	}
	got := conditionCSS(w)
	want := []string{
		".layer",
		"position:absolute",
		"inset:0",
		"pointer-events:none",
		"z-index:1",
		".layer.lightning",
		"z-index:2",
		".clouds",
		"radial-gradient",
		".rain",
		".rain .drop",
		".snow",
		".snow span",
		".fog",
		"linear-gradient",
		".storm",
		".lightning",
	}
	for _, s := range want {
		if !strings.Contains(got, s) {
			t.Errorf("conditionCSS() missing %q in %q", s, got)
		}
	}
	if strings.Contains(got, "@keyframes") {
		t.Errorf("conditionCSS() must not define @keyframes: %q", got)
	}
}
