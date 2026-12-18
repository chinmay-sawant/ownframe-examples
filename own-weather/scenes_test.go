//go:build !js

package main

import "testing"

func TestSceneMatrixLengthAndCounts(t *testing.T) {
	m := sceneMatrix()
	if len(m) != 24 {
		t.Fatalf("len(sceneMatrix()) = %d, want 24", len(m))
	}
	for _, cond := range conditions {
		n := 0
		for _, c := range m {
			if c.Condition == cond {
				n++
			}
		}
		if n != 4 {
			t.Errorf("condition %q appears %d times, want 4", cond, n)
		}
	}
}

func TestSceneMatrixPhases(t *testing.T) {
	want := map[int]string{0: "night", 6: "dawn", 12: "day", 18: "dusk"}
	seen := map[int]bool{}
	for _, c := range sceneMatrix() {
		if c.Condition != "rain" {
			continue
		}
		if c.Phase != want[c.Hour] {
			t.Errorf("rain hour %d: phase = %q, want %q", c.Hour, c.Phase, want[c.Hour])
		}
		seen[c.Hour] = true
	}
	for h := range want {
		if !seen[h] {
			t.Errorf("rain hour %d missing from sceneMatrix()", h)
		}
	}
}

func TestSceneClassTransitions(t *testing.T) {
	cases := []struct {
		hour int
		want string
	}{
		{5, "night-rain"},
		{6, "dawn-rain"},
		{17, "day-rain"}, // 17:00 = 1020, sunset-30 = 1050, so still day
		{18, "dusk-rain"},
		{19, "night-rain"},
	}
	for _, tc := range cases {
		if got := sceneClass("rain", tc.hour, 360, 1080); got != tc.want {
			t.Errorf("sceneClass(\"rain\", %d, 360, 1080) = %q, want %q", tc.hour, got, tc.want)
		}
	}
}

func TestSceneClassClearDay(t *testing.T) {
	if got := sceneClass("clear", 12, 360, 1080); got != "day-clear" {
		t.Errorf("sceneClass(\"clear\", 12, 360, 1080) = %q, want %q", got, "day-clear")
	}
}
