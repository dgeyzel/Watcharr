package youtube

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
)

var (
	initialData = []byte("var ytInitialData = ")

	canonicalID = regexp.MustCompile(`<link rel="canonical" href="https://www\.youtube\.com/channel/(UC[A-Za-z0-9_-]{22})"`)
	ogTag       = regexp.MustCompile(`<meta property="og:(title|description|image)" content="([^"]*)"`)

	// "573 thousand subscribers, 83 videos" or "1.2M subscribers".
	countText = regexp.MustCompile(`(?i)([\d.,]+)\s*(thousand|million|billion|k|m|b)?\s+(subscriber|video)s?\b`)
)

// parseChannelPage reads a channel page. YouTube embeds the page's data as
// json; the page's meta tags are the fallback if that changes shape.
func parseChannelPage(body []byte) (Channel, bool) {
	ch := Channel{}
	if i := bytes.Index(body, initialData); i >= 0 {
		var data any
		// Decode stops at the end of the object, ignoring the rest of the page.
		if err := json.NewDecoder(bytes.NewReader(body[i+len(initialData):])).Decode(&data); err == nil {
			readInitialData(data, &ch)
		}
	}
	readMetaTags(body, &ch)
	return ch, entity.IsYouTubeChannelID(ch.ID) && ch.Title != ""
}

func readInitialData(data any, ch *Channel) {
	if meta, ok := find(data, "channelMetadataRenderer").(map[string]any); ok {
		ch.ID = str(meta["externalId"])
		ch.Title = str(meta["title"])
		ch.Description = str(meta["description"])
		ch.AvatarURL = largestImage(meta["avatar"], "thumbnails")
		ch.Handle = handleFromURL(str(meta["vanityChannelUrl"]))
		if urls, ok := meta["ownerUrls"].([]any); ok && ch.Handle == "" && len(urls) > 0 {
			ch.Handle = handleFromURL(str(urls[0]))
		}
	}
	// Only look in the page header, videos further down have counts too.
	header := find(data, "pageHeaderViewModel")
	ch.BannerURL = fullBanner(largestImage(find(header, "imageBannerViewModel"), "sources"))
	walkStrings(find(header, "contentMetadataViewModel"), func(s string) {
		for _, m := range countText.FindAllStringSubmatch(s, -1) {
			n := parseCount(m[1], m[2])
			if strings.EqualFold(m[3], "subscriber") {
				ch.Subscribers = max(ch.Subscribers, n)
			} else {
				ch.VideoCount = max(ch.VideoCount, n)
			}
		}
	})
}

// readMetaTags fills in what's still missing.
func readMetaTags(body []byte, ch *Channel) {
	if ch.ID == "" {
		if m := canonicalID.FindSubmatch(body); m != nil {
			ch.ID = string(m[1])
		}
	}
	for _, m := range ogTag.FindAllSubmatch(body, -1) {
		v := html.UnescapeString(string(m[2]))
		switch string(m[1]) {
		case "title":
			ch.Title = orElse(ch.Title, v)
		case "description":
			ch.Description = orElse(ch.Description, v)
		case "image":
			if isImageURL(v) {
				ch.AvatarURL = orElse(ch.AvatarURL, v)
			}
		}
	}
}

func orElse(s string, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

func str(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

// find returns the first value stored under key, at any depth.
func find(v any, key string) any {
	switch v := v.(type) {
	case map[string]any:
		if found, ok := v[key]; ok {
			return found
		}
		for _, c := range v {
			if found := find(c, key); found != nil {
				return found
			}
		}
	case []any:
		for _, c := range v {
			if found := find(c, key); found != nil {
				return found
			}
		}
	}
	return nil
}

func walkStrings(v any, fn func(s string)) {
	switch v := v.(type) {
	case string:
		fn(v)
	case map[string]any:
		for _, c := range v {
			walkStrings(c, fn)
		}
	case []any:
		for _, c := range v {
			walkStrings(c, fn)
		}
	}
}

// largestImage picks the widest image of a list of {url, width} under key.
func largestImage(v any, key string) string {
	list, _ := find(v, key).([]any)
	best, bestWidth := "", -1.0
	for _, e := range list {
		m, _ := e.(map[string]any)
		u := str(m["url"])
		if strings.HasPrefix(u, "//") {
			u = "https:" + u
		}
		w, _ := m["width"].(float64)
		if w > bestWidth && isImageURL(u) {
			best, bestWidth = u, w
		}
	}
	return best
}

// fullBanner asks for the whole 16:9 banner. The page links to a thin strip
// cropped out of it, too low for a page backdrop.
func fullBanner(u string) string {
	if base, _, ok := strings.Cut(u, "="); ok {
		return base + "=w1920"
	}
	return u
}

// handleFromURL gets "@name" from "http://www.youtube.com/@name".
func handleFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if h := strings.Trim(u.Path, "/"); strings.HasPrefix(h, "@") && !strings.Contains(h, "/") {
		return h
	}
	return ""
}

func parseCount(num string, unit string) uint64 {
	n, err := strconv.ParseFloat(strings.ReplaceAll(num, ",", ""), 64)
	if err != nil {
		return 0
	}
	switch strings.ToLower(unit) {
	case "thousand", "k":
		n *= 1e3
	case "million", "m":
		n *= 1e6
	case "billion", "b":
		n *= 1e9
	}
	// Rounded, 1.15 * 1e6 isn't exact.
	return uint64(n + 0.5)
}

// parseFeed reads the channel's creation date and latest videos.
func parseFeed(body []byte) (time.Time, []domain.MediaChannelVideo, error) {
	var feed struct {
		Published time.Time `xml:"published"`
		Entries   []struct {
			VideoID   string    `xml:"videoId"`
			Title     string    `xml:"title"`
			Published time.Time `xml:"published"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal(body, &feed); err != nil {
		return time.Time{}, nil, err
	}
	videos := []domain.MediaChannelVideo{}
	for _, e := range feed.Entries {
		if e.VideoID != "" {
			videos = append(videos, domain.MediaChannelVideo{ID: e.VideoID, Name: e.Title, ReleaseDate: e.Published})
		}
	}
	return feed.Published, videos, nil
}
