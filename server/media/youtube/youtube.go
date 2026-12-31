// Package youtube reads public channel details from YouTube's own pages, so
// no API key is needed: the channel page (name, avatar, banner, counts) and
// the channel's RSS feed (latest videos, creation date).
package youtube

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	gocache "github.com/robfig/go-cache"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/util"
	"github.com/sbondCo/Watcharr/util/safefetch"
)

var (
	// The channel doesn't exist.
	ErrNotFound = errors.New("no YouTube channel found at that link")
	// The page couldn't be read (blocked, rate limited, down, markup changed).
	ErrUnreadable = errors.New("couldn't read that YouTube channel (YouTube may be blocking requests), try again later")
)

const (
	baseURL = "https://www.youtube.com/"
	// Channel pages are 2-3MB.
	fetchMaxBody = 8 << 20
	fetchTimeout = 10 * time.Second

	cacheFor = time.Hour
	// When the feed couldn't be read, so videos show up again soon.
	cachePartialFor = 5 * time.Minute
	// Don't keep asking when YouTube is refusing us.
	cacheErrorFor = time.Minute
)

// Hosts channel images are served from.
var imageDomains = []string{"yt3.googleusercontent.com", "yt3.ggpht.com"}

type Channel struct {
	ID          string
	Title       string
	Description string
	// With the @, empty if the channel has none.
	Handle string
	// Square avatar.
	AvatarURL string
	// Wide (16:9) banner, empty if the channel has none.
	BannerURL string
	// 0 when unknown (hidden by the channel).
	Subscribers uint64
	VideoCount  uint64
	// When the channel was created, zero if unknown.
	Created time.Time
	// Newest first.
	Videos []domain.MediaChannelVideo
}

// URL returns the channel's page on YouTube.
func (c Channel) URL() string {
	if c.Handle != "" {
		return pageURL(c.Handle)
	}
	return pageURL("channel/" + c.ID)
}

func (c Channel) AsMedia() domain.Media {
	return domain.Media{
		Type:            domain.MediaTypeYouTubeChannel,
		IDs:             domain.MediaIDs{YouTube: c.ID},
		Name:            c.Title,
		Summary:         c.Description,
		ExtPosterPath:   c.AvatarURL,
		ExtBackdropPath: c.BannerURL,
		Homepage:        c.URL(),
		ReleaseDate:     c.Created,
		Channel: &domain.MediaChannel{
			Handle:      c.Handle,
			Subscribers: c.Subscribers,
			VideoCount:  c.VideoCount,
			Videos:      c.Videos,
		},
	}
}

type Client struct {
	fetch *safefetch.Fetcher
	cache *gocache.Cache
	// One fetch at a time, so simultaneous visitors cause one request.
	mu sync.Mutex
}

// New creates a client. transport may be nil to use the default one (tests
// pass their own).
func New(transport http.RoundTripper) *Client {
	f := safefetch.New(append([]string{"youtube.com"}, imageDomains...), transport).
		WithLimits(fetchTimeout, fetchMaxBody).
		// In the EU, YouTube sends browsers without this cookie to a consent
		// page instead of the channel.
		WithCookie("youtube.com", "SOCS=CAI")
	return &Client{fetch: f, cache: gocache.New(cacheFor, 10*time.Minute)}
}

// pageURL builds a youtube.com url, escaping path (handles can be in any
// script).
func pageURL(path string) string {
	return baseURL + strings.TrimPrefix((&url.URL{Path: "/" + path}).EscapedPath(), "/")
}

// Channel gets a channel by its path on youtube.com: "@handle",
// "channel/UC...", "c/name" or "user/name". Results are cached.
func (c *Client) Channel(ctx context.Context, path string) (Channel, error) {
	key := cacheKey(path)
	if ch, err, ok := c.cached(key); ok {
		return ch, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	// Someone else may have fetched it while we waited.
	if ch, err, ok := c.cached(key); ok {
		return ch, err
	}
	// The result is cached for everyone, so finish even if this caller leaves
	// (the fetcher has its own timeout).
	ch, complete, err := c.fetchChannel(context.WithoutCancel(ctx), path)
	if err != nil {
		c.cache.Set(key, err, cacheErrorFor)
		return Channel{}, err
	}
	d := cacheFor
	if !complete {
		d = cachePartialFor
	}
	c.cache.Set(key, ch, d)
	c.cache.Set(cacheKey("channel/"+ch.ID), ch, d)
	return ch, nil
}

// cacheKey lowercases everything but channel ids, which are case sensitive.
func cacheKey(path string) string {
	if strings.HasPrefix(path, "channel/") {
		return path
	}
	return strings.ToLower(path)
}

func (c *Client) cached(key string) (Channel, error, bool) {
	v, ok := c.cache.Get(key)
	if !ok {
		return Channel{}, nil, false
	}
	switch v := v.(type) {
	case Channel:
		return v, nil, true
	case error:
		return Channel{}, v, true
	}
	return Channel{}, nil, false
}

// fetchChannel also reports if everything (the feed too) could be read.
func (c *Client) fetchChannel(ctx context.Context, path string) (Channel, bool, error) {
	u := pageURL(path)
	body, _, err := c.fetch.Get(ctx, u)
	if err != nil {
		if errors.Is(err, safefetch.ErrNotFound) {
			return Channel{}, false, ErrNotFound
		}
		slog.Warn("youtube: channel page fetch failed", "url", u, "error", err)
		return Channel{}, false, ErrUnreadable
	}
	ch, ok := parseChannelPage(body)
	if !ok {
		slog.Warn("youtube: no channel details on page", "url", u)
		return Channel{}, false, ErrUnreadable
	}

	// The feed is a bonus, the channel is usable without it.
	feedURL := baseURL + "feeds/videos.xml?channel_id=" + ch.ID
	feed, _, err := c.fetch.Get(ctx, feedURL)
	if err != nil {
		slog.Warn("youtube: feed fetch failed", "url", feedURL, "error", err)
		return ch, false, nil
	}
	created, videos, err := parseFeed(feed)
	if err != nil {
		slog.Warn("youtube: couldn't parse feed", "url", feedURL, "error", err)
		return ch, false, nil
	}
	ch.Created = created
	ch.Videos = videos
	return ch, true, nil
}

// Image downloads a channel image, making sure it really is one.
func (c *Client) Image(ctx context.Context, imageURL string) ([]byte, error) {
	if !isImageURL(imageURL) {
		return nil, safefetch.ErrNotAllowed
	}
	b, _, err := c.fetch.Get(ctx, imageURL)
	if err != nil {
		return nil, err
	}
	if t := http.DetectContentType(b); !strings.HasPrefix(t, "image/") {
		return nil, fmt.Errorf("not an image: %s", t)
	}
	return b, nil
}

func isImageURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	for _, d := range imageDomains {
		if util.HostMatchesDomain(u.Host, d) {
			return true
		}
	}
	return false
}
