package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"os"
	"path"
	"time"

	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/media/youtube"
	"gorm.io/gorm/clause"
)

// How long until a listed channel's saved details are refreshed again.
const channelRefreshAfter = time.Hour

// cachedChannel gets a channel's Content row. A zero ID means there is none.
func (s *Service) cachedChannel(channelID string) (entity.Content, error) {
	var c entity.Content
	res := s.db.
		Where("type = ? AND tmdb_id = ?", entity.YOUTUBE, entity.YouTubeContentID(channelID)).
		Limit(1).Find(&c)
	return c, res.Error
}

// GetOrCacheChannel gets a channel from our db, saving it first if needed.
func (s *Service) GetOrCacheChannel(channelID string) (entity.Content, error) {
	if !entity.IsYouTubeChannelID(channelID) {
		return entity.Content{}, youtube.ErrNotFound
	}
	c, err := s.cachedChannel(channelID)
	if err != nil {
		slog.Error("GetOrCacheChannel: query failed", "error", err)
		return c, errors.New("failed to look up channel")
	}
	if c.ID != 0 {
		return c, nil
	}
	ch, err := s.youtube.Channel(context.Background(), "channel/"+channelID)
	if err != nil {
		return entity.Content{}, err
	}
	return s.saveChannel(ch, c)
}

// ChannelDetails gets a channel's details for its page. Channels on the list
// still work (with less detail) when YouTube can't be reached.
func (s *Service) ChannelDetails(ctx context.Context, channelID string) (domain.Media, error) {
	if !entity.IsYouTubeChannelID(channelID) {
		return domain.Media{}, youtube.ErrNotFound
	}
	saved, err := s.cachedChannel(channelID)
	if err != nil {
		slog.Error("ChannelDetails: query failed", "error", err)
		return domain.Media{}, errors.New("failed to look up channel")
	}
	ch, err := s.youtube.Channel(ctx, "channel/"+channelID)
	if err != nil {
		if saved.ID != 0 {
			return domain.NewMediaFromContent(&saved), nil
		}
		return domain.Media{}, err
	}
	m := ch.AsMedia()
	if saved.ID == 0 {
		return m, nil
	}
	refreshKey := "youtube-refreshed:" + channelID
	if _, done := ContentStore.Get(refreshKey); !done {
		ContentStore.Set(refreshKey, true, channelRefreshAfter)
		if updated, err := s.saveChannel(ch, saved); err == nil {
			saved = updated
		}
	}
	// Our copy of the avatar keeps working when the channel changes it.
	if saved.PosterPath != "" {
		m.ExtPosterPath = saved.PosterPath
	}
	if m.ReleaseDate.IsZero() && saved.ReleaseDate != nil {
		m.ReleaseDate = *saved.ReleaseDate
	}
	return m, nil
}

// saveChannel creates or updates a channel's Content row. old is the existing
// row, if there is one.
func (s *Service) saveChannel(ch youtube.Channel, old entity.Content) (entity.Content, error) {
	c := entity.Content{
		TmdbID:     entity.YouTubeContentID(ch.ID),
		YoutubeID:  ch.ID,
		Type:       entity.YOUTUBE,
		Title:      ch.Title,
		Overview:   ch.Description,
		PosterPath: s.saveAvatar(ch, old.PosterPath),
		// Kept when the feed (where it comes from) couldn't be read.
		ReleaseDate: old.ReleaseDate,
	}
	if !ch.Created.IsZero() {
		c.ReleaseDate = &ch.Created
	}
	res := s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tmdb_id"}, {Name: "type"}},
		DoUpdates: clause.AssignmentColumns([]string{"title", "overview", "poster_path", "release_date", "youtube_id"}),
	}).Create(&c)
	if res.Error != nil {
		slog.Error("saveChannel: failed", "channel_id", ch.ID, "error", res.Error)
		return entity.Content{}, errors.New("failed to cache channel in database")
	}
	return s.cachedChannel(ch.ID)
}

// saveAvatar downloads the avatar and returns its poster path. The name
// depends on the avatar's url, so a new avatar is a new file and browsers
// never show an outdated one. If the download fails the old poster is kept,
// or the avatar is linked to directly.
func (s *Service) saveAvatar(ch youtube.Channel, oldPath string) string {
	if ch.AvatarURL == "" {
		return oldPath
	}
	sum := sha256.Sum256([]byte(ch.AvatarURL))
	posterPath := "/yt-" + ch.ID + "-" + hex.EncodeToString(sum[:4]) + ".jpg"
	file := path.Join(config.DataPath, "img", posterPath)
	if _, err := os.Stat(file); err == nil {
		return posterPath
	}
	img, err := s.youtube.Image(context.Background(), ch.AvatarURL)
	if err == nil {
		if err = os.MkdirAll(path.Dir(file), 0764); err == nil {
			err = os.WriteFile(file, img, 0644)
		}
	}
	if err != nil {
		slog.Error("saveAvatar: failed", "channel_id", ch.ID, "error", err)
		if oldPath != "" {
			return oldPath
		}
		return ch.AvatarURL
	}
	return posterPath
}
