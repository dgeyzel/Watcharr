package app_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sbondCo/Watcharr/app"
	"github.com/sbondCo/Watcharr/feature/content"
	"github.com/sbondCo/Watcharr/internal/testutil/testserver"
	"github.com/sbondCo/Watcharr/internal/testutil/ytstub"
	"github.com/sbondCo/Watcharr/util/safefetch"
)

// newYouTubeServer returns a server that sees the stub channel, and a switch
// that makes YouTube refuse every request.
func newYouTubeServer(t *testing.T) (*testserver.Server, string, *atomic.Bool) {
	t.Helper()
	content.ContentStore.Flush()
	down := &atomic.Bool{}
	stub := ytstub.Handler(ytstub.FixturesDir())
	sites := safefetch.NewFakeSites(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		stub.ServeHTTP(w, r)
	}))
	t.Cleanup(sites.Close)
	s := testserver.NewWithOptions(t, app.Options{FetchTransport: sites.Transport()})
	return s, s.SeedAdmin(), down
}

type channelMedia struct {
	Type string `json:"type"`
	IDs  struct {
		TMDB    int    `json:"tmdb"`
		YouTube string `json:"youtube"`
	} `json:"ids"`
	Name          string `json:"name"`
	ExtPosterPath string `json:"extPosterPath"`
	Watched       struct {
		ID     uint    `json:"id"`
		Status string  `json:"status"`
		Tier   *string `json:"tier"`
	} `json:"watched"`
	Channel *struct {
		Handle string `json:"handle"`
		Videos []any  `json:"videos"`
	} `json:"channel"`
}

type channelResults struct {
	TotalResults int            `json:"totalResults"`
	Results      []channelMedia `json:"results"`
}

func addChannel(s *testserver.Server, token string) uint {
	return s.AddWatched(token, map[string]any{
		"contentType": "youtube", "youtubeId": ytstub.ChannelID,
		"status": "WATCHING", "tier": "A", "thoughts": "Lovely.",
	})
}

func TestSearchYouTubeChannel(t *testing.T) {
	s, token, down := newYouTubeServer(t)
	search := func(q string) (int, channelResults) {
		rec := s.Do(http.MethodGet, "/api/search?preferMyList=true&query="+url.QueryEscape(q), nil, token)
		return rec.Code, testserver.DecodeJSON[channelResults](t, rec)
	}
	for _, q := range []string{
		"https://www.youtube.com/@backwoods",
		"youtube.com/@backwoods/videos",
		"https://m.youtube.com/@backwoods?si=abc",
		"https://www.youtube.com/channel/" + ytstub.ChannelID,
		"@backwoods",
	} {
		code, res := search(q)
		if code != http.StatusOK || len(res.Results) != 1 {
			t.Fatalf("%s: %d %+v", q, code, res)
		}
		m := res.Results[0]
		if m.Type != "youtube_channel" || m.IDs.YouTube != ytstub.ChannelID || m.IDs.TMDB != 0 || m.Name != ytstub.Title || m.Watched.ID != 0 {
			t.Errorf("%s: %+v", q, m)
		}
	}
	if code, res := search("https://www.youtube.com/@nobody"); code != http.StatusOK || res.TotalResults != 0 {
		t.Errorf("unknown channel: %d %+v", code, res)
	}
	// Once listed, the result knows.
	id := addChannel(s, token)
	if _, res := search("@backwoods"); len(res.Results) != 1 || res.Results[0].Watched.ID != id {
		t.Errorf("listed channel: %+v", res)
	}
	// Problems are reported, not shown as "no results".
	down.Store(true)
	if rec := s.Do(http.MethodGet, "/api/search?query=@other", nil, token); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "YouTube") {
		t.Errorf("blocked: %d %s", rec.Code, rec.Body.String())
	}
}

func TestYouTubeChannelOnTheList(t *testing.T) {
	s, token, _ := newYouTubeServer(t)
	page := "/api/content/youtube/" + ytstub.ChannelID
	id := addChannel(s, token)
	s.AddWatched(token, map[string]any{"contentType": "movie", "tmdbId": 550, "status": "FINISHED"})

	rec := s.Do(http.MethodGet, page, nil, token)
	m := testserver.DecodeJSON[channelMedia](t, rec)
	if rec.Code != http.StatusOK || m.Watched.ID != id || m.Watched.Tier == nil || *m.Watched.Tier != "A" || m.Channel == nil || len(m.Channel.Videos) != 2 {
		t.Fatalf("details: %d %s", rec.Code, rec.Body.String())
	}
	// The avatar is our own copy, and really there.
	if !strings.HasPrefix(m.ExtPosterPath, "/yt-") {
		t.Errorf("poster: %s", m.ExtPosterPath)
	}
	if rec := s.Do(http.MethodGet, "/api/img"+m.ExtPosterPath, nil, ""); rec.Code != http.StatusOK || rec.Body.Len() == 0 {
		t.Errorf("poster file: %d", rec.Code)
	}

	// Filter by type.
	for q, want := range map[string]int{"youtube": 1, "movie": 1, "movie,youtube": 2, "tv": 0} {
		rec := s.Do(http.MethodGet, "/api/watched?page=1&limit=10&type="+q, nil, token)
		if got := testserver.DecodeJSON[channelResults](t, rec); got.TotalResults != want {
			t.Errorf("type=%s: %d results, want %d", q, got.TotalResults, want)
		}
	}

	// The same entry can be retiered, and can't be added twice.
	if rec := s.Do(http.MethodPut, fmt.Sprintf("/api/watched/%d", id), map[string]any{"tier": "S"}, token); rec.Code != http.StatusOK {
		t.Errorf("set tier: %d %s", rec.Code, rec.Body.String())
	}
	again := map[string]any{"contentType": "youtube", "youtubeId": ytstub.ChannelID, "status": "FINISHED"}
	if rec := s.Do(http.MethodPost, "/api/watched", again, token); rec.Code != http.StatusForbidden {
		t.Errorf("added twice: %d", rec.Code)
	}
	for _, bad := range []string{"", "nope", "../../etc/passwd", "UCunknown_channel_000000"} {
		if rec := s.Do(http.MethodPost, "/api/watched", map[string]any{"contentType": "youtube", "youtubeId": bad}, token); rec.Code == http.StatusOK {
			t.Errorf("added channel %q", bad)
		}
	}
}

func TestPublicYouTubeChannel(t *testing.T) {
	s, token, _ := newYouTubeServer(t)
	paths := []string{"/api/public/watched/youtube/" + ytstub.ChannelID, "/api/public/content/youtube/" + ytstub.ChannelID}
	for _, p := range paths {
		if rec := s.Do(http.MethodGet, p, nil, ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s before adding: %d", p, rec.Code)
		}
	}
	id := addChannel(s, token)

	rec := s.Do(http.MethodGet, "/api/public/watched?type=youtube", nil, "")
	list := testserver.DecodeJSON[struct {
		Results []struct {
			MediaType string `json:"mediaType"`
			TmdbID    int    `json:"tmdbId"`
			YoutubeID string `json:"youtubeId"`
			Tier      string `json:"tier"`
			Review    string `json:"review"`
		} `json:"results"`
	}](t, rec)
	if len(list.Results) != 1 {
		t.Fatalf("public list: %s", rec.Body.String())
	}
	if r := list.Results[0]; r.MediaType != "youtube" || r.TmdbID != 0 || r.YoutubeID != ytstub.ChannelID || r.Tier != "A" || r.Review != "Lovely." {
		t.Errorf("public item: %+v", r)
	}
	for _, p := range paths {
		if rec := s.Do(http.MethodGet, p, nil, ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), ytstub.Title) {
			t.Errorf("%s: %d %s", p, rec.Code, rec.Body.String())
		}
	}
	if rec := s.Do(http.MethodGet, "/api/public/stats", nil, ""); !strings.Contains(rec.Body.String(), `"titles":1,"movies":0,"shows":0,"channels":1`) {
		t.Errorf("stats: %s", rec.Body.String())
	}
	// Looking channels up is for the admin only.
	if rec := s.Do(http.MethodGet, "/api/content/youtube/"+ytstub.ChannelID, nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous lookup: %d", rec.Code)
	}

	s.Do(http.MethodPut, fmt.Sprintf("/api/watched/%d", id), map[string]any{"hidden": true}, token)
	for _, p := range paths {
		if rec := s.Do(http.MethodGet, p, nil, ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s while hidden: %d", p, rec.Code)
		}
	}
}

// Listed channels keep their page when YouTube can't be reached.
func TestYouTubeUnreachable(t *testing.T) {
	s, token, down := newYouTubeServer(t)
	addChannel(s, token)

	// A second server on the same data has nothing in memory.
	sites := safefetch.NewFakeSites(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(sites.Close)
	s.Engine = app.NewEngine(s.DB, s.Cfg, app.Options{FetchTransport: sites.Transport()})
	down.Store(true)

	rec := s.Do(http.MethodGet, "/api/content/youtube/"+ytstub.ChannelID, nil, token)
	m := testserver.DecodeJSON[channelMedia](t, rec)
	if rec.Code != http.StatusOK || m.Name != ytstub.Title || m.Watched.ID == 0 || !strings.HasPrefix(m.ExtPosterPath, "/yt-") {
		t.Errorf("listed channel: %d %s", rec.Code, rec.Body.String())
	}
	if rec := s.Do(http.MethodGet, "/api/public/content/youtube/"+ytstub.ChannelID, nil, ""); rec.Code != http.StatusOK {
		t.Errorf("public page: %d", rec.Code)
	}
	if rec := s.Do(http.MethodGet, "/api/content/youtube/UCsome_other_channel_000", nil, token); rec.Code != http.StatusBadGateway {
		t.Errorf("unlisted channel: %d", rec.Code)
	}
}

// An export can be restored, and a url resolves to an importable channel.
func TestImportYouTubeChannel(t *testing.T) {
	s, token, _ := newYouTubeServer(t)
	rec := s.Do(http.MethodPost, "/api/import/resolve", map[string]string{"url": "https://www.youtube.com/@backwoods"}, token)
	res := testserver.DecodeJSON[struct {
		Candidates []struct {
			MediaType string `json:"mediaType"`
			YoutubeID string `json:"youtubeId"`
			Year      int    `json:"year"`
		} `json:"candidates"`
	}](t, rec)
	if len(res.Candidates) != 1 || res.Candidates[0].MediaType != "youtube" || res.Candidates[0].YoutubeID != ytstub.ChannelID || res.Candidates[0].Year != 2011 {
		t.Fatalf("resolve: %d %s", rec.Code, rec.Body.String())
	}
	if rec := s.Do(http.MethodPost, "/api/import/resolve", map[string]string{"url": "@nobody"}, token); rec.Code != http.StatusNotFound {
		t.Errorf("resolve unknown: %d", rec.Code)
	}

	row := map[string]any{"name": "x", "type": "youtube", "youtubeId": ytstub.ChannelID, "status": "FINISHED", "tier": "B"}
	want := []string{"IMPORT_SUCCESS", "IMPORT_EXISTS"}
	got := []string{}
	for range want {
		rec := s.Do(http.MethodPost, "/api/import", row, token)
		got = append(got, testserver.DecodeJSON[struct{ Type string }](t, rec).Type)
	}
	if !slices.Equal(got, want) {
		t.Errorf("imports: %v, want %v", got, want)
	}
	// The export has what a restore needs.
	if rec := s.Do(http.MethodGet, "/api/watched", nil, token); !strings.Contains(rec.Body.String(), `"youtubeId":"`+ytstub.ChannelID+`"`) {
		t.Errorf("export: %s", rec.Body.String())
	}
}
