package entity

import (
	"crypto/sha256"
	"encoding/binary"
	"regexp"
)

var youtubeChannelID = regexp.MustCompile(`^UC[A-Za-z0-9_-]{22}$`)

// IsYouTubeChannelID reports if id looks like a channel id ("UC" + 22
// characters). Always check before using one in a url or file name.
func IsYouTubeChannelID(id string) bool {
	return youtubeChannelID.MatchString(id)
}

// YouTubeContentID turns a channel id into the number stored as the
// `tmdb_id` of its Content row.
//
// Content (and everything matching watched entries to it) is keyed by type and
// a number, which TMDB gives us for movies and shows. Channels only have a
// text id, so the number is derived from it. It never clashes with TMDB ids,
// since the type is part of the key, and is kept to 52 bits so JavaScript can
// hold it exactly.
func YouTubeContentID(channelID string) int {
	sum := sha256.Sum256([]byte(channelID))
	return int(binary.BigEndian.Uint64(sum[:8]) >> 12)
}
