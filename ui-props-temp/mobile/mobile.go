// Package mobile is the Android entry for the TEMPORARY ui-props check.
package mobile

// Dummy exists so ebitenmobile bind will compile this package.
func Dummy() {}

func init() {
	if err := start(); err != nil {
		panic(err)
	}
}
