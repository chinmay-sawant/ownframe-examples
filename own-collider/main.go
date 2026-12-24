// Command own-collider is an illustrative particle accelerator prototype.
package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func main() {
	web := flag.Bool("web", false, "serve a still picture in a browser")
	addr := flag.String("addr", "127.0.0.1:8198", "web address")
	flag.Parse()

	a, err := newApp(uint64(time.Now().UnixNano()), !*web)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if *web {
		if err := a.refresh(ctx); err != nil {
			log.Fatal(err)
		}
		err = ownframe.Serve(ctx, a.page, *addr)
	} else {
		err = runWindow(ctx, a)
	}
	if err != nil {
		log.Fatal(err)
	}
}
