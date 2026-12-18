//go:build !js

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	"github.com/chinmay-sawant/ownframe"
)

const (
	maxPhotoBytes  = 2 << 20
	maxPhotoPixels = 8_000_000
	maxHTMLBytes   = 8 << 20
	photoWidth     = 180
)

func photoSource(data []byte) (string, error) {
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (kind != "png" && kind != "jpeg") || len(data) > maxPhotoBytes || cfg.Height <= 0 || cfg.Width > maxPhotoPixels/cfg.Height {
		return "", errors.New("use PNG or JPEG up to 2 MiB and 8 MP")
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		return "", errors.New("invalid image")
	}
	return "data:image/" + kind + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func validateSource(src string) error {
	_, encoded, ok := strings.Cut(src, ",")
	if !ok {
		return errors.New("expected an embedded image")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return errors.New("invalid image encoding")
	}
	canonical, err := photoSource(data)
	if err != nil {
		return err
	}
	if canonical != src {
		return errors.New("image format mismatch")
	}
	return nil
}

func (s *studio) drop(_ context.Context, files []ownframe.Drop) error {
	for _, f := range files {
		if s.Desktop && f.IsDir && f.Path != "" {
			if err := s.openProject(f.Path, ""); err != nil {
				s.projectError(err)
			}
			break
		}
		if f.IsDir || f.Read == nil || f.Size > maxPhotoBytes {
			s.Status = "Drop a PNG or JPEG up to 2 MiB"
			continue
		}
		data, err := f.Read()
		if err != nil {
			s.Status = "Image read failed"
			continue
		}
		src, err := photoSource(data)
		if err != nil {
			s.Status = err.Error()
			continue
		}
		s.record()
		s.insert("Photo", 0, 0)
		l := &s.Layers[s.Selected]
		l.Image = src
		l.Asset = photoID(src)
		s.page.SetImage(l.Asset, data)
		l.W = min(photoWidth, s.Width)
		l.H = min(photoWidth, s.Height)
		l.X = (s.Width - l.W) / half
		l.Y = (s.Height - l.H) / half
		l.Color = "transparent"
		l.Extra = "object-fit:cover;object-position:center;"
	}
	s.refresh()
	return nil
}

func photoID(src string) string { return fmt.Sprintf("photo-%x", sha256.Sum256([]byte(src))) }

func (s *studio) registerPhoto(src string) {
	_, encoded, _ := strings.Cut(src, ",")
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err == nil {
		s.page.SetImage(photoID(src), data)
	}
}
