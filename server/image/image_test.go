package image

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/internal/testutil"
)

func TestDownloadAndInsertFromUrl(t *testing.T) {
	testutil.SetupLogging()
	db := testutil.SetupDB(t)

	// Serve a generated PNG locally, so the test doesn't depend on an
	// outside site being up.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(testPNG(t))
	}))
	defer srv.Close()

	i, err := NewSaver(db, "test", ValidateOptions{}).
		DownloadAndInsertFromUrl(srv.URL + "/homepage.png")
	if err != nil {
		t.Fatalf("DownloadAndInsert call failed: %v", err)
	}

	if i.ID == 0 || i.Path == "" || i.BlurHash == "" {
		t.Fatal("returned entity.Image doesn't have certain fields!",
			"id", i.ID, "path", i.Path, "blurhash", i.BlurHash)
	}

	fullImgDataPath := path.Join(config.DataPath, i.Path)

	// Verify file exists and looks right.
	if fi, err := os.Stat(fullImgDataPath); err != nil {
		t.Fatalf("os.stat failed %v", err)
	} else if fi.Size() <= 1 {
		t.Fatalf("image file size doesn't seem right: %v", fi.Size())
	} else if filepath.Ext(fi.Name()) != ".jpg" {
		t.Fatalf("image file name doesn't have .jpg ext: %s", fi.Name())
	}

	if err := os.Remove(fullImgDataPath); err != nil {
		// Not a fatal error because this is extra logic only for testing,
		// but failing test because something in the real logic might possibly
		// have something to do with it failing and we should probably know.
		t.Errorf("removing the image file errored: %v", err)
	}

	// Verify image is in db
	var c int64
	if res := db.
		Model(&entity.Image{}).
		Where(&entity.Image{ID: i.ID}).
		Count(&c); res.Error != nil {
		t.Fatalf("verification query failed: %v", res.Error)
	}
	if c != 1 {
		t.Fatalf("count of images in db doesn't look right: %v", c)
	}
}

// testPNG returns a small gradient PNG.
func testPNG(t *testing.T) []byte {
	t.Helper()
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, 64, 48))
	for x := 0; x < 64; x++ {
		for y := 0; y < 48; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 5), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encoding test png failed: %v", err)
	}
	return buf.Bytes()
}
