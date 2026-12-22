package instagram

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDownloadImageOmitsHostBody(t *testing.T) {
	const hostBody = "not-an-image \x1b[31msecret-page"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, hostBody, http.StatusBadGateway)
	}))
	defer server.Close()

	_, _, _, err := DownloadImage(context.Background(), server.Client(), server.URL+"/pic.jpg", "ann", CookieBundle{})
	if err == nil {
		t.Fatal("expected fetch error")
	}
	if strings.Contains(err.Error(), "secret-page") || strings.ContainsRune(err.Error(), '\x1b') {
		t.Fatalf("error includes host body: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "502") {
		t.Fatalf("error = %q, want status", err.Error())
	}
}

func TestParseUsername(t *testing.T) {
	cases := map[string]string{
		"@   ":                               "",
		"@sportg33k":                         "sportg33k",
		" sportg33k ":                        "sportg33k",
		"https://www.instagram.com/foo/":     "foo",
		"https://instagram.com/bar/":         "bar",
		"https://www.instagram.com/baz/reel": "baz",
	}
	for input, want := range cases {
		if got := ParseUsername(input); got != want {
			t.Fatalf("ParseUsername(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuildItemsCopiesFields(t *testing.T) {
	profile := Profile{
		ProfilePicURL:   "pic",
		ProfilePicURLHD: "hd",
		Media: []MediaItem{
			{
				URL:       "m1",
				IsVideo:   false,
				Shortcode: "s1",
				TakenAt:   1,
				Username:  "user",
				Caption:   "cap",
			},
			{
				URL:     "m2",
				IsVideo: true,
			},
		},
	}
	items := BuildItems(profile, true, false)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Kind != "avatar" || items[0].URL != "hd" {
		t.Fatalf("expected avatar hd, got kind=%q url=%q", items[0].Kind, items[0].URL)
	}
	if items[1].URL != "m1" || items[1].Username != "user" || items[1].Caption != "cap" {
		t.Fatalf("expected media with fields, got url=%q user=%q cap=%q", items[1].URL, items[1].Username, items[1].Caption)
	}
}

func TestEnsurePNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	data, err := EnsurePNG(buf.Bytes())
	if err != nil {
		t.Fatalf("EnsurePNG: %v", err)
	}
	if len(data) < 8 || !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatalf("expected png header")
	}
}

func TestItemOutput(t *testing.T) {
	items := []Item{
		{URL: "avatar", Kind: "avatar"},
		{URL: "photo", Kind: "media", IsVideo: true, Shortcode: "abc", TakenAt: 1, Username: "demo", Caption: "a & b"},
	}
	var out bytes.Buffer
	if err := WriteJSON(&out, items); err != nil {
		t.Fatal(err)
	}
	const want = `[
  {
    "url": "avatar",
    "kind": "avatar",
    "is_video": false
  },
  {
    "url": "photo",
    "kind": "media",
    "is_video": true,
    "shortcode": "abc",
    "taken_at": 1,
    "username": "demo",
    "caption": "a \u0026 b"
  }
]
`
	if out.String() != want {
		t.Fatalf("unexpected JSON: %s", out.String())
	}
	out.Reset()
	if err := WriteURLs(&out, items); err != nil {
		t.Fatal(err)
	}
	if out.String() != "avatar\nphoto\n" {
		t.Fatalf("unexpected URLs: %q", out.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestItemOutputPropagatesWriteErrors(t *testing.T) {
	for _, write := range []func(io.Writer, []Item) error{WriteJSON, WriteURLs} {
		if err := write(brokenWriter{}, []Item{{URL: "demo"}}); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("got %v, want closed pipe", err)
		}
	}
}
