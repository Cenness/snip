package main

import (
	"bytes"
	"crypto/rand"
	"image"
	"image/png"
	"time"
)

func mustRandom(b []byte) {
	if _, err := rand.Read(b); err != nil {
		panic("snip: crypto/rand failed: " + err.Error())
	}
}

const nameAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

// GenerateFileName returns YYYYMMDD followed by 8 random URI-safe characters.
func GenerateFileName(t time.Time) string {
	var b [8]byte
	mustRandom(b[:])
	out := make([]byte, 0, 16)
	out = t.AppendFormat(out, "20060102")
	for _, v := range b {
		out = append(out, nameAlphabet[int(v)&63])
	}
	return string(out)
}

// EncodePNG encodes the image as PNG (the only output format).
func EncodePNG(img *Img) ([]byte, error) {
	m := image.NewNRGBA(image.Rect(0, 0, img.W, img.H))
	for i, p := range img.Pix {
		m.Pix[4*i+0] = byte(p >> 16)
		m.Pix[4*i+1] = byte(p >> 8)
		m.Pix[4*i+2] = byte(p)
		m.Pix[4*i+3] = 0xFF
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, m); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
