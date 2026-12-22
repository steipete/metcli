package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/steipete/metcli/internal/cliopt"
	"github.com/steipete/metcli/internal/inline"
	"github.com/steipete/metcli/internal/instagram"
	"github.com/steipete/metcli/internal/version"
	"golang.org/x/term"
)

type CLI struct {
	Version   kong.VersionFlag `help:"Print version and exit"`
	Instagram InstagramCmd     `cmd:"" help:"Instagram helpers"`
}

type InstagramCmd struct {
	Profile InstagramProfileCmd `cmd:"" help:"Show profile images"`
	Feed    InstagramFeedCmd    `cmd:"" help:"Show feed images"`
	Home    InstagramHomeCmd    `cmd:"" help:"Show home timeline images"`
	URLs    InstagramURLsCmd    `cmd:"" name:"urls" help:"List profile image URLs"`
}

type FormatFlags struct {
	Inline bool `help:"shorthand for --format inline"`
	URL    bool `help:"shorthand for --format url"`
	JSON   bool `help:"shorthand for --format json"`
}

type GridFlags struct {
	GridCols  int `help:"grid columns" default:"4"`
	ThumbCols int `help:"thumb width in cells (0 = auto)" default:"0"`
	ThumbPx   int `help:"thumbnail size in px" default:"256"`
	PaddingPx int `help:"padding between thumbs in px" default:"8"`
}

type InstagramProfileCmd struct {
	User   string `arg:"" optional:"" name:"user" help:"Username or profile URL"`
	Format string `help:"auto|inline|url|json" default:"auto"`
	FormatFlags
	Max           int    `help:"max items (0 = all)" default:"0"`
	Avatar        bool   `help:"include profile picture" default:"true" negatable:""`
	IncludeVideos bool   `help:"include video thumbnails" default:"true" negatable:""`
	Profile       string `help:"Chrome profile name/dir or Cookies DB path"`
	Names         string `help:"comma-separated cookie names"`
	GridFlags
	PageSize int `help:"images per grid page (0 = auto)" default:"0"`
}

type InstagramFeedCmd struct {
	User   string `arg:"" optional:"" name:"user" help:"Username or profile URL"`
	Format string `help:"url|inline|json" default:"url"`
	FormatFlags
	Max           int    `help:"max items (0 = all)" default:"0"`
	Avatar        bool   `help:"include profile picture" default:"true" negatable:""`
	IncludeVideos bool   `help:"include video thumbnails" default:"true" negatable:""`
	Source        string `help:"main|api" default:"api"`
	PageSize      int    `help:"items per API page (1-50)" default:"50"`
	Profile       string `help:"Chrome profile name/dir or Cookies DB path"`
	Names         string `help:"comma-separated cookie names"`
	GridFlags
	PageGridSize int `help:"images per grid page (0 = auto)" default:"0"`
}

type InstagramURLsCmd struct {
	User          string `arg:"" optional:"" name:"user" help:"Username or profile URL"`
	Max           int    `help:"max items (0 = all)" default:"0"`
	Avatar        bool   `help:"include profile picture" default:"true" negatable:""`
	IncludeVideos bool   `help:"include video thumbnails" default:"true" negatable:""`
	Source        string `help:"main|api" default:"api"`
	PageSize      int    `help:"items per API page (1-50)" default:"50"`
	Profile       string `help:"Chrome profile name/dir or Cookies DB path"`
	Names         string `help:"comma-separated cookie names"`
}

type InstagramHomeCmd struct {
	Format string `help:"url|inline|json" default:"inline"`
	FormatFlags
	Max           int    `help:"max items (0 = all)" default:"0"`
	IncludeVideos bool   `help:"include video thumbnails" default:"true" negatable:""`
	Text          bool   `help:"show username + caption" default:"true" negatable:""`
	PageSize      int    `help:"items per API page (1-50)" default:"50"`
	Profile       string `help:"Chrome profile name/dir or Cookies DB path"`
	Names         string `help:"comma-separated cookie names"`
	GridFlags
	PageGridSize int `help:"images per grid page (0 = auto)" default:"0"`
}

func (cli *CLI) Validate(ctx *kong.Context) error {
	for _, path := range ctx.Path {
		if path.Flag == nil {
			continue
		}
		name := path.Flag.Name
		switch name {
		case "profile", "names", "source", "format":
			if err := cliopt.Validate(name, ctx.Value(path).String()); err != nil {
				return err
			}
		case "max":
			if ctx.Value(path).Int() < 0 {
				return fmt.Errorf("--max must be non-negative")
			}
		}
	}
	return nil
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli, kong.Name("metcli"), kong.UsageOnError(), kong.Vars{"version": "metcli " + version.Version})
	if err := ctx.Run(); err != nil {
		fail(err)
	}
}

func (flags FormatFlags) resolveFormat(raw string, allowAuto bool) (string, error) {
	switch {
	case flags.JSON:
		return "json", nil
	case flags.URL:
		return "url", nil
	case flags.Inline:
		return "inline", nil
	}

	format := strings.ToLower(strings.TrimSpace(raw))
	switch format {
	case "inline", "url", "json":
		return format, nil
	case "auto":
		if allowAuto {
			if term.IsTerminal(int(os.Stdout.Fd())) && inline.Detect() != inline.ProtocolNone {
				return "inline", nil
			}
			return "url", nil
		}
	}
	return "", fmt.Errorf("unsupported format: %s", format)
}

func (cmd *InstagramProfileCmd) Run() error {
	username := instagram.ParseUsername(cmd.User)
	if username == "" {
		return fmt.Errorf("username or profile URL required")
	}
	format, err := cmd.resolveFormat(cmd.Format, true)
	if err != nil {
		return err
	}

	cookies, items, warnings, err := loadInstagramItems(context.Background(), username, cmd.Profile, cmd.Names,
		"api", 50, cmd.Max, cmd.Avatar, cmd.IncludeVideos)
	if err != nil {
		return err
	}
	printWarnings(warnings)
	if format == "inline" && len(items) > 0 {
		return cmd.renderGrid(items, username, cookies, cmd.PageSize)
	}
	return printItems(format, items)
}

func (cmd *InstagramFeedCmd) Run() error {
	username := instagram.ParseUsername(cmd.User)
	if username == "" {
		return fmt.Errorf("username or profile URL required")
	}
	format, err := cmd.resolveFormat(cmd.Format, false)
	if err != nil {
		return err
	}
	cookies, items, warnings, err := loadInstagramItems(context.Background(), username, cmd.Profile, cmd.Names,
		cmd.Source, cmd.PageSize, cmd.Max, cmd.Avatar, cmd.IncludeVideos)
	if err != nil {
		return err
	}
	printWarnings(warnings)
	if format == "inline" && len(items) > 0 {
		return cmd.renderGrid(items, username, cookies, cmd.PageGridSize)
	}
	return printItems(format, items)
}

func (cmd *InstagramURLsCmd) Run() error {
	username := instagram.ParseUsername(cmd.User)
	if username == "" {
		return fmt.Errorf("username or profile URL required")
	}
	_, items, warnings, err := loadInstagramItems(context.Background(), username, cmd.Profile, cmd.Names,
		cmd.Source, cmd.PageSize, cmd.Max, cmd.Avatar, cmd.IncludeVideos)
	if err != nil {
		return err
	}
	printWarnings(warnings)
	return instagram.WriteURLs(os.Stdout, items)
}

func (cmd *InstagramHomeCmd) Run() error {
	format, err := cmd.resolveFormat(cmd.Format, false)
	if err != nil {
		return err
	}

	ctx := context.Background()
	if format == "inline" {
		return cmd.runInlineStream(ctx)
	}
	_, items, warnings, err := loadHomeItems(ctx, cmd.Profile, cmd.Names, cmd.PageSize, cmd.Max, cmd.IncludeVideos)
	if err != nil {
		return err
	}
	printWarnings(warnings)
	return printItems(format, items)
}

func printItems(format string, items []instagram.Item) error {
	if len(items) == 0 {
		fmt.Fprintln(os.Stderr, "[metcli] no images to render")
		return nil
	}
	if format == "json" {
		return instagram.WriteJSON(os.Stdout, items)
	}
	return instagram.WriteURLs(os.Stdout, items)
}

func loadInstagramItems(
	ctx context.Context,
	username string,
	profilePath string,
	namesRaw string,
	source string,
	pageSize int,
	max int,
	avatar bool,
	includeVideos bool,
) (instagram.CookieBundle, []instagram.Item, []string, error) {
	names := parseNames(namesRaw)
	cookies, warnings, err := instagram.LoadCookies(ctx, profilePath, names)
	if err != nil {
		return cookies, nil, warnings, err
	}

	profile, err := instagram.FetchProfile(ctx, username, cookies)
	if err != nil {
		return cookies, nil, warnings, err
	}

	normalizedSource := strings.ToLower(strings.TrimSpace(source))
	switch normalizedSource {
	case "main":
		// keep profile.Media as-is
	case "api":
		media, err := instagram.FetchUserMedia(ctx, username, profile, cookies, max, pageSize)
		if err != nil {
			if len(media) == 0 {
				return cookies, nil, warnings, err
			}
			warnings = append(warnings, fmt.Sprintf("media fetch warning: %s", err.Error()))
		}
		profile.Media = media
	default:
		return cookies, nil, warnings, fmt.Errorf("unsupported source: %s", source)
	}

	items := instagram.BuildItems(profile, avatar, includeVideos)
	if max > 0 && len(items) > max {
		items = items[:max]
	}
	return cookies, items, warnings, nil
}

func loadHomeItems(
	ctx context.Context,
	profilePath string,
	namesRaw string,
	pageSize int,
	max int,
	includeVideos bool,
) (instagram.CookieBundle, []instagram.Item, []string, error) {
	names := parseNames(namesRaw)
	cookies, warnings, err := instagram.LoadCookies(ctx, profilePath, names)
	if err != nil {
		return cookies, nil, warnings, err
	}

	media, err := instagram.FetchHomeFeed(ctx, cookies, max, pageSize)
	if err != nil {
		if len(media) == 0 {
			return cookies, nil, warnings, err
		}
		warnings = append(warnings, fmt.Sprintf("home feed warning: %s", err.Error()))
	}

	profile := instagram.Profile{Media: media}
	items := instagram.BuildItems(profile, false, includeVideos)
	if max > 0 && len(items) > max {
		items = items[:max]
	}
	return cookies, items, warnings, nil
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

func printWarnings(warnings []string) {
	if len(warnings) == 0 {
		return
	}
	_, _ = fmt.Fprintln(os.Stderr, "[metcli] warnings:")
	for _, warning := range warnings {
		_, _ = fmt.Fprintf(os.Stderr, "- %s\n", warning)
	}
}

func fail(err error) {
	_, _ = fmt.Fprintf(os.Stderr, "[metcli] %s\n", err.Error())
	os.Exit(1)
}
