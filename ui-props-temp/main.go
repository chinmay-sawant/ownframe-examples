//go:build !js

// Command ui-props-temp is a TEMPORARY manual check for the seven UI
// properties blinkless now exports (cursor, pointer-events, user-select,
// caret-color, resize, appearance, touch-action). Run it with ./run.sh.
package main

import (
	"context"
	"log"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/ui-props-temp/props"
)

func main() {
	p, err := props.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := ownframe.Run(context.Background(), p); err != nil {
		log.Fatal(err)
	}
}
