//go:build android || ios

package mobile

import (
	"context"
	"fmt"

	"github.com/chinmay-sawant/ownframe"
	"github.com/chinmay-sawant/ownframe-examples/ui-props-temp/props"
)

func start() error {
	p, err := props.New()
	if err != nil {
		return fmt.Errorf("mobile: props: %w", err)
	}

	inputPage = p

	if err := ownframe.BindMobile(context.Background(), p); err != nil {
		return fmt.Errorf("mobile: bind: %w", err)
	}

	return nil
}
