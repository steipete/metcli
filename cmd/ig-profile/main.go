package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/steipete/metcli/internal/cliopt"
	"github.com/steipete/metcli/internal/inline"
	"github.com/steipete/metcli/internal/instagram"
	"github.com/steipete/metcli/internal/version"
	"golang.org/x/term"
)

func main() {
	var (
		versionFlag       = flag.Bool("version", false, "print version and exit")
		formatFlag        = flag.String("format", "auto", "auto|inline|url|json")
		maxFlag           = flag.Int("max", 12, "max items (0 = all)")
		profileFlag       = flag.String("profile", "", "Chrome profile name/dir or Cookies DB path")
		namesFlag         = flag.String("names", "", "comma-separated cookie names")
		userFlag          = flag.String("user", "", "Instagram username or profile URL")
		avatarFlag        = flag.Bool("avatar", true, "include profile picture")
		includeVideosFlag = flag.Bool("include-videos", true, "include video thumbnails")
		colsFlag          = flag.Int("cols", 28, "inline width in cells")
		rowsFlag          = flag.Int("rows", 0, "inline height in cells (0 = auto)")
		jsonFlag          = flag.Bool("json", false, "shorthand for --format json")
		urlFlag           = flag.Bool("url", false, "shorthand for --format url")
		inlineFlag        = flag.Bool("inline", false, "shorthand for --format inline")
	)

	flag.Usage = func() {
		_, _ = fmt.Fprintln(os.Stdout, "ig-profile")
		_, _ = fmt.Fprintln(os.Stdout, "\nUsage:\n  ig-profile [--format auto|inline|url|json] [--max N] [--avatar] [--profile <name|path>] <username|url>")
		_, _ = fmt.Fprintln(os.Stdout, "\nExamples:\n  ig-profile --inline sportg33k\n  ig-profile --format url https://www.instagram.com/sportg33k/\n  ig-profile --avatar --max 6 sportg33k")
	}

	if err := cliopt.Parse(flag.CommandLine, os.Args[1:]); err != nil {
		fail(err)
	}
	if *versionFlag {
		fmt.Println("ig-profile " + version.Version)
		return
	}

	if flag.NArg() > 1 || (*userFlag != "" && flag.NArg() != 0) {
		fail(fmt.Errorf("pass options before the username and specify only one user"))
	}
	if *maxFlag < 0 {
		fail(fmt.Errorf("--max must be non-negative"))
	}
	username := strings.TrimSpace(*userFlag)
	if username == "" {
		args := flag.Args()
		if len(args) > 0 {
			username = strings.TrimSpace(args[0])
		}
	}
	username = instagram.ParseUsername(username)
	if username == "" {
		fail(fmt.Errorf("username or profile URL required"))
	}

	format := strings.ToLower(strings.TrimSpace(*formatFlag))
	if *jsonFlag {
		format = "json"
	}
	if *urlFlag {
		format = "url"
	}
	if *inlineFlag {
		format = "inline"
	}
	if format == "auto" {
		if term.IsTerminal(int(os.Stdout.Fd())) && inline.Detect() != inline.ProtocolNone {
			format = "inline"
		} else {
			format = "url"
		}
	}
	if format != "inline" && format != "url" && format != "json" {
		fail(fmt.Errorf("unsupported format: %s", format))
	}

	names := parseNames(*namesFlag)
	ctx := context.Background()
	cookies, warnings, err := instagram.LoadCookies(ctx, *profileFlag, names)
	if err != nil {
		fail(err)
	}
	if len(warnings) > 0 {
		_, _ = fmt.Fprintln(os.Stderr, "[ig-profile] sweetcookie warnings:")
		for _, w := range warnings {
			_, _ = fmt.Fprintf(os.Stderr, "- %s\n", w)
		}
	}

	profile, err := instagram.FetchProfile(ctx, username, cookies)
	if err != nil {
		fail(err)
	}
	media, err := instagram.FetchUserMedia(ctx, username, profile, cookies, *maxFlag, 50)
	if err != nil {
		if len(media) == 0 {
			fail(err)
		}
		_, _ = fmt.Fprintf(os.Stderr, "[ig-profile] media fetch warning: %s\n", err.Error())
	}
	profile.Media = media
	if len(profile.Media) == 0 {
		_, _ = fmt.Fprintln(os.Stderr, "[ig-profile] no profile media returned")
	}

	items := instagram.BuildItems(profile, *avatarFlag, *includeVideosFlag)
	if *maxFlag > 0 && len(items) > *maxFlag {
		items = items[:*maxFlag]
	}
	if len(items) == 0 {
		_, _ = fmt.Fprintln(os.Stderr, "[ig-profile] no images to render")
		return
	}

	switch format {
	case "json":
		if err := instagram.WriteJSON(os.Stdout, items); err != nil {
			fail(err)
		}
	case "url":
		if err := instagram.WriteURLs(os.Stdout, items); err != nil {
			fail(err)
		}
	case "inline":
		renderInline(items, username, cookies, *colsFlag, *rowsFlag)
	default:
		fail(fmt.Errorf("unsupported format: %s", format))
	}
}

func renderInline(items []instagram.Item, username string, cookies instagram.CookieBundle, cols, rows int) {
	protocol := inline.Detect()
	if protocol == inline.ProtocolNone {
		if err := instagram.WriteURLs(os.Stdout, items); err != nil {
			fail(err)
		}
		return
	}

	writer := bufio.NewWriter(os.Stdout)

	client := instagram.ImageClient()
	nextID := uint32(1)
	for _, item := range items {
		data, width, height, err := instagram.DownloadImage(
			context.Background(),
			client,
			item.URL,
			username,
			cookies,
		)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "[ig-profile] %s\n", err.Error())
			continue
		}
		imageCols := cols
		imageRows := rows
		if imageRows == 0 {
			imageRows = inline.EstimateRows(imageCols, width, height, inline.CellAspectRatio())
		}

		switch protocol {
		case inline.ProtocolIterm:
			inline.SendItermInline(writer, inline.ItermFile{
				Name:        instagram.InlineName(item.Shortcode),
				Data:        data,
				WidthCells:  imageCols,
				HeightCells: imageRows,
				Stretch:     true,
			})
		case inline.ProtocolKitty:
			pngData, err := instagram.EnsurePNG(data)
			if err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "[ig-profile] %s\n", err.Error())
				continue
			}
			inline.SendKittyPNG(writer, nextID, pngData, imageCols, imageRows)
			nextID++
		}
		fmt.Fprintln(writer)
		if err := writer.Flush(); err != nil {
			fail(err)
		}
	}
}

func parseNames(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return instagram.DefaultCookieNames()
	}
	parts := strings.Split(trimmed, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	if len(out) == 0 {
		return instagram.DefaultCookieNames()
	}
	return out
}

func fail(err error) {
	_, _ = fmt.Fprintf(os.Stderr, "[ig-profile] %s\n", err.Error())
	os.Exit(1)
}
