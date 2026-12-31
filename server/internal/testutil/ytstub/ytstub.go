// Package ytstub serves a made up YouTube channel (server/testdata/youtube),
// so tests and the e2e seed never touch the real YouTube.
package ytstub

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const (
	ChannelID = "UCbackwoods_test_channel"
	Handle    = "@backwoods"
	Title     = "Backwoods Test"
)

// FixturesDir returns the absolute path to `server/testdata/youtube`.
func FixturesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "testdata", "youtube")
}

// Handler answers for youtube.com and its image host. Use it with
// safefetch.NewFakeSites.
func Handler(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file := ""
		switch r.Host + r.URL.Path {
		case "www.youtube.com/" + Handle, "www.youtube.com/channel/" + ChannelID, "www.youtube.com/c/backwoods":
			file = "channel.html"
		case "www.youtube.com/feeds/videos.xml":
			if r.URL.Query().Get("channel_id") == ChannelID {
				file = "feed.xml"
			}
		case "www.youtube.com/@consent":
			// What a page without a channel (e.g. a consent page) looks like.
			w.Write([]byte("<html><title>Before you continue</title></html>"))
			return
		case "yt3.googleusercontent.com/avatar=s900-c-k":
			w.Header().Set("Content-Type", "image/png")
			w.Write(avatar())
			return
		}
		if file == "" {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write(b)
	})
}

func avatar() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 90, 90))
	for x := range 90 {
		for y := range 90 {
			img.Set(x, y, color.RGBA{uint8(40 + x), 110, uint8(60 + y), 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}
