package main

import (
	"context"
	"embed"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

//go:embed fonts/*.ttf
var fontAssets embed.FS

// The renderer resolves @font-face via HTTP. Only serve the embedded files,
// on a private loopback port, for the lifetime of this reader.
func (p *press) startFonts() error {
	listener, err := new(net.ListenConfig).Listen(context.Background(), "tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	p.localFonts = make(map[string]string)
	for _, face := range fontFiles {
		name := strings.ReplaceAll(strings.ToLower(face.Alias), " ", "-") + ".ttf"
		data, err := fontAssets.ReadFile("fonts/" + name)
		if err != nil {
			_ = listener.Close()
			return err
		}
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "font/ttf")
			_, _ = w.Write(data)
		})
		p.localFonts[face.Alias] = "http://" + listener.Addr().String() + "/" + name
	}
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second, IdleTimeout: 10 * time.Second, WriteTimeout: 5 * time.Second}
	p.closeFonts = server.Close
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("embedded font service: %v", err)
		}
	}()
	return nil
}
