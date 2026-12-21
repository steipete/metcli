package instagram

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestItemCaption(t *testing.T) {
	item := feedItem{
		Caption: &feedCaption{Text: " hello "},
	}
	if got := itemCaption(item); got != "hello" {
		t.Fatalf("expected caption from struct, got %q", got)
	}

	item = feedItem{CaptionText: " world "}
	if got := itemCaption(item); got != "world" {
		t.Fatalf("expected caption from text, got %q", got)
	}
}

func TestFeedItemToMediaPhoto(t *testing.T) {
	item := feedItem{
		MediaType: 1,
		ImageVersions: imageVersions{Candidates: []imageCandidate{
			{URL: "small", Width: 10, Height: 10},
			{URL: "large", Width: 40, Height: 20},
		}},
		Code:    "abc",
		TakenAt: 123,
		User:    feedUser{Username: "tester"},
		Caption: &feedCaption{Text: "cap"},
	}
	items := feedItemToMedia(item)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	got := items[0]
	if got.URL != "large" {
		t.Fatalf("expected best candidate, got %q", got.URL)
	}
	if got.IsVideo {
		t.Fatalf("expected photo")
	}
	if got.Shortcode != "abc" {
		t.Fatalf("expected shortcode abc, got %q", got.Shortcode)
	}
	if got.Username != "tester" || got.Caption != "cap" {
		t.Fatalf("expected username/caption, got %q/%q", got.Username, got.Caption)
	}
	if got.TakenAt != 123 {
		t.Fatalf("expected taken_at 123, got %d", got.TakenAt)
	}
}

func TestFeedItemToMediaVideo(t *testing.T) {
	item := feedItem{
		MediaType:    2,
		ThumbnailURL: "thumb",
		Shortcode:    "xyz",
		User:         feedUser{Username: "video_user"},
		CaptionText:  "hello",
	}
	items := feedItemToMedia(item)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	got := items[0]
	if got.URL != "thumb" {
		t.Fatalf("expected thumbnail url, got %q", got.URL)
	}
	if !got.IsVideo {
		t.Fatalf("expected video")
	}
	if got.Shortcode != "xyz" {
		t.Fatalf("expected shortcode xyz, got %q", got.Shortcode)
	}
	if got.Username != "video_user" || got.Caption != "hello" {
		t.Fatalf("expected username/caption, got %q/%q", got.Username, got.Caption)
	}
}

func TestFeedItemToMediaCarousel(t *testing.T) {
	item := feedItem{
		MediaType: 8,
		CarouselMedia: []carouselMedia{
			{
				MediaType:     1,
				ImageVersions: imageVersions{Candidates: []imageCandidate{{URL: "c1", Width: 5, Height: 5}}},
			},
			{
				MediaType:    2,
				ThumbnailURL: "c2",
			},
		},
		Code:    "car",
		User:    feedUser{Username: "carousel_user"},
		Caption: &feedCaption{Text: "cap"},
	}
	items := feedItemToMedia(item)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].URL != "c1" || items[1].URL != "c2" {
		t.Fatalf("unexpected urls: %q %q", items[0].URL, items[1].URL)
	}
	for _, got := range items {
		if got.Shortcode != "car" {
			t.Fatalf("expected shortcode car, got %q", got.Shortcode)
		}
		if got.Username != "carousel_user" || got.Caption != "cap" {
			t.Fatalf("expected username/caption, got %q/%q", got.Username, got.Caption)
		}
	}
}

func TestPickBestCandidate(t *testing.T) {
	candidates := []imageCandidate{
		{URL: "a", Width: 10, Height: 10},
		{URL: "b", Width: 40, Height: 5},
		{URL: "c", Width: 30, Height: 10},
	}
	if got := pickBestCandidate(candidates); got != "c" {
		t.Fatalf("expected best candidate c, got %q", got)
	}
}

func TestBestCandidateSkipsEmptyURLs(t *testing.T) {
	got := pickBestCandidate([]imageCandidate{
		{URL: " ", Width: 200, Height: 100},
		{URL: " small ", Width: 40, Height: 30},
		{URL: "same-size", Width: 30, Height: 40},
	})
	if got != "small" {
		t.Fatalf("best usable URL = %q, want small", got)
	}
}

func TestFeedPageSize(t *testing.T) {
	for input, want := range map[int]int{-1: 50, 0: 50, 1: 1, 25: 25, 50: 50, 51: 50} {
		if size := feedPageSize(input); size != want {
			t.Errorf("page size %d: got %d, want %d", input, size, want)
		}
	}
}

type feedTransport func(*http.Request) (*http.Response, error)

func (f feedTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestBufferedHomeFeedPreservesOrderAndLimits(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	calls := 0
	http.DefaultTransport = feedTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.Query().Get("count") != "50" {
			t.Fatalf("unexpected page size %s", req.URL.RawQuery)
		}
		var page string
		switch req.URL.Query().Get("max_id") {
		case "":
			page = `{"items":[{"media_type":2,"thumbnail_url":"a"}],"more_available":true,"next_max_id":"second"}`
		case "second":
			page = `{"items":[{"media_type":2,"thumbnail_url":"a"},{"media_type":2,"thumbnail_url":"b"},{"media_type":2,"thumbnail_url":"c"}]}`
		default:
			t.Fatal("unexpected page")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(page))}, nil
	})
	items, err := FetchHomeFeed(t.Context(), CookieBundle{}, 2, 0)
	if err != nil || calls != 2 || len(items) != 2 || items[0].URL != "a" || items[1].URL != "b" {
		t.Fatalf("got %v, %v after %d requests", items, err, calls)
	}
}
