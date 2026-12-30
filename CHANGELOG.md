# Changelog

All notable changes to this project are documented in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.1] - 2026-12-30

### Changed

- A name that is accepted or rejected differently than by 0.1.0:
  - rejected: an `xn--` label with characters outside ASCII (`xn--bücher-kva` gave `xn--bcher-isa8j`, another name);
  - rejected: an internationalized label with `-` as both its third and fourth character, after a character outside ASCII (`éa--b`, `аб--в`);
  - accepted: an internationalized label with `--` at another position, which the check in bytes took for the third and fourth (`é--a`, `а--б`);
  - accepted: full-width letters and hyphens that map to an ASCII label with `--` (`ａｂ－－ｃｄ` is `ab--cd`).

### Security

- golang.org/x/net 0.65.0 (CVE-2026-97044: CPU use on long invalid names), golang.org/x/text 0.45.0, google.golang.org/grpc 1.83.2, built with Go 1.26.12.

## [0.1.0] - 2026-10-10

### Added

- Functions `to_ascii` and `to_unicode`: conversion of domain names between Unicode and the ASCII form (Punycode) after UTS #46, nontransitional processing, label by label: the IDNA rules apply to internationalized labels, ASCII labels are checked as DNS labels (`_`, `--` inside, also next to right-to-left labels); the bidi rule covers every internationalized label of a name with a right-to-left label; a leftmost `*` wildcard, `@` and a trailing dot are kept; the result is checked as a DNS name; errors name the label position and the reason, never the name

[Unreleased]: https://github.com/5xxeu/terraform-provider-idna/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/5xxeu/terraform-provider-idna/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/5xxeu/terraform-provider-idna/releases/tag/v0.1.0
