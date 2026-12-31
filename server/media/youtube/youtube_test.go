package youtube

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sbondCo/Watcharr/internal/testutil/ytstub"
	"github.com/sbondCo/Watcharr/util/safefetch"
)

func newClient(t *testing.T, h http.Handler) *Client {
	t.Helper()
	s := safefetch.NewFakeSites(h)
	t.Cleanup(s.Close)
	return New(s.Transport())
}

func TestChannel(t *testing.T) {
	var requests atomic.Int32
	stub := ytstub.Handler(ytstub.FixturesDir())
	c := newClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if ck, err := r.Cookie("SOCS"); err != nil || ck.Value == "" {
			t.Errorf("no consent cookie sent to %s", r.Host)
		}
		stub.ServeHTTP(w, r)
	}))
	ch, err := c.Channel(context.Background(), "@Backwoods")
	if !errors.Is(err, ErrNotFound) {
		// The stub is case sensitive, YouTube isn't.
		t.Fatalf("unexpected: %+v %v", ch, err)
	}
	c.cache.Flush()

	ch, err = c.Channel(context.Background(), ytstub.Handle)
	if err != nil {
		t.Fatal(err)
	}
	if ch.ID != ytstub.ChannelID || ch.Title != ytstub.Title || ch.Handle != ytstub.Handle {
		t.Errorf("identity: %+v", ch)
	}
	if ch.Description != "Villages, rivers & forests.\n\nA made up channel." {
		t.Errorf("description: %q", ch.Description)
	}
	// The header's counts, not the ones of a video further up the page.
	if ch.Subscribers != 573_000 || ch.VideoCount != 83 {
		t.Errorf("counts: %d subscribers, %d videos", ch.Subscribers, ch.VideoCount)
	}
	if ch.AvatarURL != "https://yt3.googleusercontent.com/avatar=s900-c-k" || ch.BannerURL != "https://yt3.googleusercontent.com/banner=w1920" {
		t.Errorf("images: %s %s", ch.AvatarURL, ch.BannerURL)
	}
	if !ch.Created.Equal(time.Date(2011, 11, 12, 10, 42, 53, 0, time.UTC)) {
		t.Errorf("created: %v", ch.Created)
	}
	if len(ch.Videos) != 2 || ch.Videos[0].ID != "videoNewest" || ch.Videos[0].Name != "Newest video" || ch.Videos[0].ReleaseDate.IsZero() {
		t.Errorf("videos: %+v", ch.Videos)
	}

	// Cached, also under its id.
	n := requests.Load()
	if _, err := c.Channel(context.Background(), "channel/"+ytstub.ChannelID); err != nil || requests.Load() != n {
		t.Errorf("not cached: %v, %d more requests", err, requests.Load()-n)
	}
}

func TestChannelErrors(t *testing.T) {
	c := newClient(t, ytstub.Handler(ytstub.FixturesDir()))
	if _, err := c.Channel(context.Background(), "@nobody"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing channel: %v", err)
	}
	if _, err := c.Channel(context.Background(), "@consent"); !errors.Is(err, ErrUnreadable) {
		t.Errorf("page without a channel: %v", err)
	}
}

// The page's meta tags are enough when the embedded data can't be used.
func TestParseChannelPageFallsBackToMetaTags(t *testing.T) {
	page := `<link rel="canonical" href="https://www.youtube.com/channel/UCbackwoods_test_channel">
		<meta property="og:title" content="Tom &amp; Jerry">
		<meta property="og:description" content="Short">
		<meta property="og:image" content="https://yt3.googleusercontent.com/x=s900">
		<script>var ytInitialData = {"broken</script>`
	ch, ok := parseChannelPage([]byte(page))
	if !ok || ch.ID != ytstub.ChannelID || ch.Title != "Tom & Jerry" || ch.Description != "Short" || ch.AvatarURL == "" {
		t.Errorf("got %+v, %v", ch, ok)
	}
	// Images from anywhere else are never used.
	if ch, _ := parseChannelPage([]byte(`<meta property="og:image" content="https://evil.example/x.png">`)); ch.AvatarURL != "" {
		t.Errorf("used %s", ch.AvatarURL)
	}
}

func TestParseCount(t *testing.T) {
	for _, c := range []struct {
		num, unit string
		want      uint64
	}{{"573", "thousand", 573_000}, {"1.15", "M", 1_150_000}, {"2.1", "K", 2100}, {"1,234", "", 1234}, {"83", "", 83}, {".", "", 0}} {
		if got := parseCount(c.num, c.unit); got != c.want {
			t.Errorf("parseCount(%q, %q) = %d, want %d", c.num, c.unit, got, c.want)
		}
	}
}

func TestImageOnlyFromYouTube(t *testing.T) {
	c := newClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<html>not an image</html>"))
	}))
	for _, u := range []string{
		"https://evil.example/a.jpg",
		"http://yt3.googleusercontent.com/a",
		"https://yt3.googleusercontent.com.evil.example/a",
		"https://yt3.googleusercontent.com/html",
	} {
		if _, err := c.Image(context.Background(), u); err == nil {
			t.Errorf("%s was accepted", u)
		}
	}
}
