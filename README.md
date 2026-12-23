# metcli

View Instagram profile and feed images in the terminal, or print image URLs and JSON.

Download the [0.1.5 release](https://github.com/steipete/metcli/releases/tag/v0.1.5)
for macOS, Linux, or Windows (Intel/AMD 64-bit or ARM64). Each archive contains
`metcli`, `ig-cookies`, and `ig-profile`; verify it against the release's
`checksums.txt` before extracting the binaries into a directory on your PATH.
Run `metcli --version` to check the installed version.

macOS binaries require macOS 12 or newer. Starting with 0.1.1, release binaries
are Developer ID signed by Peter Steinberger and notarized by Apple, so direct
downloads pass Gatekeeper. You can also install from source:

```sh
go install github.com/steipete/metcli/cmd/metcli@v0.1.5
go install github.com/steipete/metcli/cmd/ig-cookies@v0.1.5
go install github.com/steipete/metcli/cmd/ig-profile@v0.1.5
```

The source language minimum remains Go 1.25.0; `go.mod` selects patched Go
1.27.5. CI tests Go 1.26.12 and 1.27.5. Release builds use patched Go 1.26.12 to retain macOS 12 support. The macOS CI job runs each Intel snapshot binary under Rosetta.

```sh
make test build
go build -o bin/ ./cmd/...
python3 scripts/smoke.py bin
```

The smoke check requires Python 3 and exercises the built CLIs with a temporary,
synthetic Chrome cookie database. It does not use your browser profile or Keychain.

See [RELEASING.md](RELEASING.md) for the release procedure.

Pass options before the username with `ig-profile`. Omit an option to use its default. Explicit blank values for `--user`, `--profile`, `--names`, `--source`, `--format` and `--out` are errors. Each comma-separated name must be nonempty. Use `--max 0` for all items.

Use `ig-cookies --json --out ~/ig-cookies.json` to save an export in your home directory. Choose a private directory on a filesystem that enforces file permissions. The command replaces writable regular files and declines links and other special files. On Unix it uses mode `0600`. On macOS the volume must have ownership enabled. On Windows the file grants access only to the current user and the volume must support access lists. Choose a new filename instead of replacing an existing EFS-encrypted file. Without `--out`, it still prints to standard output.

## Image output

Run `metcli instagram profile --help` or `metcli instagram feed --help` for output formats and grid options. When several image sizes are available, the feed uses the largest one with a nonempty URL. For inline images, `METCLI_CELL_ASPECT` sets the terminal cell width-to-height ratio. Values outside 0.1 through 2, including `NaN`, use the default of 0.5.

If writing JSON, URLs or inline images fails, the command reports the error and exits unsuccessfully.

Home-feed terminal text removes control characters from usernames and captions. Failed image downloads report the HTTP status without printing the host response body; JSON output retains escaped source text.
