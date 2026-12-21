package instagram

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type feedResponse struct {
	Items         []feedItem  `json:"items"`
	FeedItems     []feedEntry `json:"feed_items"`
	MoreAvailable bool        `json:"more_available"`
	NextMaxID     string      `json:"next_max_id"`
}

type feedEntry struct {
	MediaOrAd feedItem `json:"media_or_ad"`
	Media     feedItem `json:"media"`
}

type feedUser struct {
	Username string `json:"username"`
}

type feedCaption struct {
	Text string `json:"text"`
}

type feedItem struct {
	MediaType     int             `json:"media_type"`
	ImageVersions imageVersions   `json:"image_versions2"`
	CarouselMedia []carouselMedia `json:"carousel_media"`
	ThumbnailURL  string          `json:"thumbnail_url"`
	Code          string          `json:"code"`
	Shortcode     string          `json:"shortcode"`
	TakenAt       int64           `json:"taken_at"`
	User          feedUser        `json:"user"`
	Caption       *feedCaption    `json:"caption"`
	CaptionText   string          `json:"caption_text"`
}

type carouselMedia struct {
	MediaType     int           `json:"media_type"`
	ImageVersions imageVersions `json:"image_versions2"`
	ThumbnailURL  string        `json:"thumbnail_url"`
}

type imageVersions struct {
	Candidates []imageCandidate `json:"candidates"`
}

type imageCandidate struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

func FetchUserMedia(
	ctx context.Context,
	username string,
	profile Profile,
	cookies CookieBundle,
	max int,
	pageSize int,
) ([]MediaItem, error) {

	out := make([]MediaItem, 0, len(profile.Media))
	seen := map[string]struct{}{}
	appendUnique := func(items []MediaItem) {
		for _, item := range items {
			if item.URL == "" {
				continue
			}
			if _, ok := seen[item.URL]; ok {
				continue
			}
			seen[item.URL] = struct{}{}
			out = append(out, item)
		}
	}

	appendUnique(profile.Media)
	if max > 0 && len(out) >= max {
		return out[:max], nil
	}

	userID := strings.TrimSpace(profile.UserID)
	if userID == "" {
		return out, nil
	}

	maxID := ""
	pageCount := 0
	for {
		pageCount++
		page, err := fetchUserFeedPage(ctx, username, userID, maxID, feedPageSize(pageSize), cookies)
		if err != nil {
			return out, err
		}
		appendUnique(page.items)
		if max > 0 && len(out) >= max {
			return out[:max], nil
		}
		if !page.moreAvailable || page.nextMaxID == "" || page.nextMaxID == maxID || pageCount > 200 {
			break
		}
		maxID = page.nextMaxID
	}

	if strings.TrimSpace(username) != "" {
		for i := range out {
			if strings.TrimSpace(out[i].Username) == "" {
				out[i].Username = username
			}
		}
	}

	return out, nil
}

func feedPageSize(size int) int {
	if size <= 0 || size > 50 {
		return 50
	}
	return size
}

type feedPage struct {
	items         []MediaItem
	moreAvailable bool
	nextMaxID     string
}

func fetchUserFeedPage(
	ctx context.Context,
	username string,
	userID string,
	maxID string,
	pageSize int,
	cookies CookieBundle,
) (feedPage, error) {
	endpoint := fmt.Sprintf(
		"https://www.instagram.com/api/v1/feed/user/%s/?count=%d",
		url.PathEscape(userID),
		pageSize,
	)
	if strings.TrimSpace(maxID) != "" {
		endpoint += "&max_id=" + url.QueryEscape(maxID)
	}

	body, status, err := doJSONRequestWithLimit(ctx, endpoint, username, cookies, 4<<20)
	if err != nil {
		return feedPage{}, fmt.Errorf("feed request failed (%d): %s", status, errText(err))
	}

	var raw feedResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return feedPage{}, err
	}

	items := make([]MediaItem, 0, len(raw.Items))
	for _, item := range raw.Items {
		items = append(items, feedItemToMedia(item)...)
	}

	return feedPage{
		items:         items,
		moreAvailable: raw.MoreAvailable,
		nextMaxID:     raw.NextMaxID,
	}, nil
}

func feedItemToMedia(item feedItem) []MediaItem {
	media := item.CarouselMedia
	if item.MediaType != 8 {
		media = []carouselMedia{{
			MediaType:     item.MediaType,
			ImageVersions: item.ImageVersions,
			ThumbnailURL:  item.ThumbnailURL,
		}}
	}
	base := MediaItem{
		Shortcode: cmp.Or(item.Code, item.Shortcode),
		TakenAt:   item.TakenAt,
		Username:  strings.TrimSpace(item.User.Username),
		Caption:   itemCaption(item),
	}
	var items []MediaItem
	for _, entry := range media {
		image := base
		image.IsVideo = entry.MediaType == 2
		if image.IsVideo {
			image.URL = strings.TrimSpace(entry.ThumbnailURL)
		}
		if image.URL == "" {
			image.URL = pickBestCandidate(entry.ImageVersions.Candidates)
		}
		if image.URL != "" {
			items = append(items, image)
		}
	}
	return items
}

func itemCaption(item feedItem) string {
	if item.Caption != nil {
		return strings.TrimSpace(item.Caption.Text)
	}
	return strings.TrimSpace(item.CaptionText)
}

func FetchHomeFeed(
	ctx context.Context,
	cookies CookieBundle,
	max int,
	pageSize int,
) ([]MediaItem, error) {
	items := make([]MediaItem, 0, feedPageSize(pageSize))
	_, err := StreamHomeFeed(ctx, cookies, max, pageSize, true, func(item MediaItem) error {
		items = append(items, item)
		return nil
	})
	return items, err
}

func StreamHomeFeed(
	ctx context.Context,
	cookies CookieBundle,
	max int,
	pageSize int,
	includeVideos bool,
	onItem func(MediaItem) error,
) (int, error) {
	if onItem == nil {
		return 0, nil
	}

	seen := map[string]struct{}{}
	count := 0
	maxID := ""
	pageCount := 0
	for {
		pageCount++
		page, err := fetchHomeFeedPage(ctx, maxID, feedPageSize(pageSize), cookies)
		if err != nil {
			return count, err
		}
		for _, item := range page.items {
			if item.URL == "" {
				continue
			}
			if item.IsVideo && !includeVideos {
				continue
			}
			if _, ok := seen[item.URL]; ok {
				continue
			}
			seen[item.URL] = struct{}{}
			if err := onItem(item); err != nil {
				return count, err
			}
			count++
			if max > 0 && count >= max {
				return count, nil
			}
		}
		if !page.moreAvailable || page.nextMaxID == "" || page.nextMaxID == maxID || pageCount > 200 {
			break
		}
		maxID = page.nextMaxID
	}

	return count, nil
}

func fetchHomeFeedPage(
	ctx context.Context,
	maxID string,
	pageSize int,
	cookies CookieBundle,
) (feedPage, error) {
	endpoint := fmt.Sprintf("https://www.instagram.com/api/v1/feed/timeline/?count=%d", pageSize)
	if strings.TrimSpace(maxID) != "" {
		endpoint += "&max_id=" + url.QueryEscape(maxID)
	}

	body, status, err := doJSONRequestWithLimit(ctx, endpoint, "", cookies, 4<<20)
	if err != nil {
		return feedPage{}, fmt.Errorf("home feed request failed (%d): %s", status, errText(err))
	}

	var raw feedResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return feedPage{}, err
	}

	items := make([]MediaItem, 0, len(raw.Items))
	for _, item := range raw.Items {
		items = append(items, feedItemToMedia(item)...)
	}
	if len(items) == 0 && len(raw.FeedItems) > 0 {
		for _, entry := range raw.FeedItems {
			if entry.MediaOrAd.Code != "" || entry.MediaOrAd.Shortcode != "" || entry.MediaOrAd.MediaType != 0 {
				items = append(items, feedItemToMedia(entry.MediaOrAd)...)
				continue
			}
			if entry.Media.Code != "" || entry.Media.Shortcode != "" || entry.Media.MediaType != 0 {
				items = append(items, feedItemToMedia(entry.Media)...)
			}
		}
	}

	return feedPage{
		items:         items,
		moreAvailable: raw.MoreAvailable,
		nextMaxID:     raw.NextMaxID,
	}, nil
}

func pickBestCandidate(candidates []imageCandidate) string {
	var best string
	var bestScore int
	for _, candidate := range candidates {
		url := strings.TrimSpace(candidate.URL)
		score := candidate.Width * candidate.Height
		if url != "" && (best == "" || score > bestScore) {
			best, bestScore = url, score
		}
	}
	return best
}

func doJSONRequestWithLimit(
	ctx context.Context,
	endpoint string,
	username string,
	cookies CookieBundle,
	limit int64,
) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	applyHeaders(req, username, cookies)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode != http.StatusOK {
		return body, resp.StatusCode, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return body, resp.StatusCode, nil
}
