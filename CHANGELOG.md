# Changelog

## Unreleased

- Update Sweetcookie to 0.3.1 for stricter checks on blank selectors before profile access.
- Use mode `0600` for `ig-cookies --out` on Unix. Use a volume with ownership enabled on macOS or access lists on Windows. Replacements require a writable regular file.

## 0.1.5 - 2026-12-22

**Highlights:** Blank profile and cookie selections now fail before metcli reads a profile. Sweetcookie 0.3.0 adds Linux Flatpak profile support and safer URL errors.

- Reject blank selections, empty output paths and negative item limits before reading a profile. Report misplaced options in the standalone helpers.
- Update Sweetcookie to 0.3.0 for Linux Flatpak profile support and safer URL errors.

## 0.1.4 - 2026-12-21

**Highlights:** Keep feed images when the largest size has no URL, report failed JSON and URL writes, and include Go security fixes for HTTP and MIME.

- Keep feed images when the largest candidate lacks a URL, and use the default terminal cell aspect ratio for NaN.
- Report failed JSON and URL writes instead of silently losing output.
- Update Sweetcookie to 0.2.0 and use Go 1.27.5 for source builds and 1.26.12 for macOS 12-compatible releases.

## 0.1.3 - 2026-11-15

**Highlights:** Harden Instagram home-feed output against terminal control sequences and update compatible dependencies and Go toolchains.

- Strip terminal control characters from home-feed usernames/captions and omit failed image response bodies from diagnostics. Thanks @SebTardif.
- Use Go 1.27.4 for source builds and Go 1.26.11 for macOS 12-compatible releases while retaining the Go 1.25.0 language minimum; update Kong to 1.17.0 and Sweetcookie to 0.1.0 and SQLite to the last Go 1.25-compatible 1.59.0.

## 0.1.2 - 2026-10-23

**Highlights:** Fix GO-2026-6809 in crypto/x509 with patched Go toolchains while retaining macOS 12 support.

- Security: select Go 1.27.3 for source builds and Go 1.26.10 for macOS 12-compatible releases to fix GO-2026-6809, preserving the Go 1.25.0 language minimum.
- Move macOS CI and signed release verification to Xcode 27, preserve macOS 12 with patched Go 1.26.9, test current Go 1.27.2, and verify all Intel CLIs under Rosetta.
- Add safe, non-publishing release dry runs through the updated shared workflow.

## 0.1.1 - 2026-09-14

**Highlights:** macOS downloads are signed and notarized.

- Release binaries for macOS are now Developer ID signed and notarized, so direct downloads pass Gatekeeper.
- Fix release-note publication and verify the published body against the finalized changelog.

## 0.1.0 - 2026-09-13

**Highlights:** First release.

- Publish macOS, Linux, and Windows archives containing `metcli`, `ig-cookies`, and `ig-profile`, with SHA-256 checksums and `--version` output.
- Prefer Go 1.25.14 while retaining Go 1.25.0 compatibility; verify both toolchains and synthetic cookie export in CI.
- Update the SQLite cookie-reader dependency to v1.58.0, retaining its required libc v1.75.6.
