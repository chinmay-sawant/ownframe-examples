//go:build !js

package main

// SceneCase is one cell of the capture matrix: a condition at a fixed hour.
type SceneCase struct {
	Condition string
	Hour      int
	Phase     string
}

var conditions = []string{"clear", "cloudy", "rain", "snow", "fog", "storm"}

func sceneClass(cond string, hour, sunrise, sunset int) string {
	return dayPhase(hour, sunrise, sunset) + "-" + cond
}

func sceneMatrix() []SceneCase {
	const sunrise, sunset = 360, 1080 // 06:00, 18:00
	hours := []int{0, 6, 12, 18}
	out := make([]SceneCase, 0, len(conditions)*len(hours))
	for _, cond := range conditions {
		for _, hour := range hours {
			out = append(out, SceneCase{Condition: cond, Hour: hour, Phase: dayPhase(hour, sunrise, sunset)})
		}
	}
	return out
}
