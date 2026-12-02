# Changelog

This fork starts from upstream [yunginnanet/HellPot](https://github.com/yunginnanet/HellPot) at commit `0ba62c9`. No version has been tagged yet, so everything below is unreleased.

## Unreleased

### Compatibility

Configuration keys and defaults, the log structure (JSON keys, levels, messages, field order), the HTTP behavior (except unix socket mode, see Fixed), and the Docker image layout (`/app`, `/config`, `/logs`, port `8080`, entrypoint) are unchanged. The image user is now non-root, and `debug = false` / `trace = false` now really hide those levels (see Changed).

Two differences in log *text*, both at debug or trace level and both coming from the updated fasthttp library, not from HellPot: `END_ON_ERR` now reports `fasthttputil: connection closed` instead of `connection closed`, and the "non-GET request" line now reads `fasthttp: non-get request received`.

### Added

- `performance.max_conns_per_ip` (environment variable `HELLPOT_PERFORMANCE_MAX__CONNS__PER__IP`): maximum simultaneous connections per remote IP. The default is `10`, the value that was hard-coded, and `0` means unlimited. Behind a reverse proxy all clients share the proxy's IP, so the old fixed limit capped the whole instance and refused the extra clients with HTTP 429.
- Docker image published to `ghcr.io/sirterrific/hellpot` (`linux/amd64`, `linux/arm64`) by a new workflow, rebuilt on every push to `main`, on `v*` tags and weekly.
- `govulncheck` step in CI.
- First unit test (`heffalump/heffalump_test.go`).
- `README.fr.md` (French translation), this changelog, and a rewritten README that documents every configuration key, the command line, the Docker image, the log format and the default-handling behavior of `-c`.

### Changed

- Go modules updated: fasthttp 1.63.0 to 1.74.0, zerolog 1.34.0 to 1.35.1, koanf/v2 2.2.1 to 2.3.7, koanf file provider 1.2.0 to 1.2.1, golang.org/x/term 0.32.0 to 0.46.0, golang.org/x/sys 0.33.0 to 0.48.0, plus their indirect dependencies. The `go` directive is now 1.26.0 (required by the updated dependencies) and the `toolchain` line was removed.
- Go module renamed to `github.com/SirTerrific/HellPot` (imports and README links updated). Use `go install github.com/SirTerrific/HellPot/cmd/HellPot@latest`.
- Dockerfile: build image `golang:1.27`, runtime image `distroless/static-debian13` (was `static-debian11`), native cross-compilation for multi-arch builds, optional `VERSION` build argument, `org.opencontainers.image.source` label points to this repository.
- CI: runs on the latest stable Go (Go 1.26.0 has known standard-library vulnerabilities reported by `govulncheck`), `actions/checkout` v5, `actions/setup-go` v6. Dependabot now also tracks Docker base images (weekly).
- CI: all GitHub Actions are pinned to a commit SHA (tag kept in a comment); Dependabot updates them.
- Docker image now runs as the non-root user `65532` (`distroless/static-debian13:nonroot`). It starts as root only to give `/logs` and its files to `PUID`:`PGID` (new environment variables, default `65532`), then switches to that user, so a root owned host directory mounted on `/logs` works without a manual `chown`. With `cap_drop: [ALL]`, add `cap_add: [CHOWN, SETUID, SETGID]`; without them HellPot warns and stays root. If the log file cannot be created, HellPot now warns and logs to the console only instead of exiting.
- `debug = false` and `trace = false` now hide the debug and trace lines. They used to be written anyway, because the global level was only ever raised. This removes lines from the logs of installs that had both settings off, including the fasthttp debug messages (HTTP 429 refusals).
- Tests added for the blacklisted user agent, `robots.txt` content and environment list options.
- Release binaries now embed the tag name (for example `v1.2.3`, shown as `1.2.3` by `--banner`). The workflow used to embed the full git ref.

### Fixed

- Unix socket mode (`use_unix_socket`) was served by a default fasthttp server instead of the configured one, so `deception.server_name` was ignored (the response said `Server: fasthttp`, revealing the real server) and the request read timeout, request size limit and GET-only mode did not apply. It now uses the configured server. Behavior change, only for unix socket users: those limits now apply. `max_conns_per_ip` still does not apply to unix sockets (no client IP).
- An empty or padded item in a list option (`HELLPOT_HTTP_UAGENT__STRING__BLACKLIST=curl,`, `a, b`) is now dropped or trimmed. An empty user agent match was found in every request, so every visitor got a 404.
- The markov stream restarted (new `<html>` header) every ~4 KB and wasted work retrying empty reads. `WriteHell` now streams one continuous body and returns the client error.
- An invalid `http.unix_socket_permissions` (not octal) used to leave the socket with mode 0 without any message. HellPot now prints the error and exits.
- `robots.txt` handler passed generated content as a `Fprintf` format string (`go vet` error): a `%` in a configured path would have corrupted the output.

- A configuration file that exists but fails to parse was silently overwritten with the defaults. HellPot now prints the error and exits.
- With `-c`, the built-in defaults were not applied, so a missing key took its zero value (for example no route at all, or socket permissions `000`). Defaults are now applied first and the file overrides them.
- List options set by environment variable (`HELLPOT_HTTP_ROUTER_PATHS`, `HELLPOT_HTTP_UAGENT__STRING__BLACKLIST`) came out empty. They are now read as comma separated lists.
- `--help` now prints the usage (it used to start the server). The usage shows the real version and the right `--genconfig` file name, and also works when stdout is not a terminal.

### Removed

- The `git.tcp.direct/kayos/common` dependency (replaced by a 20 line decoder in `internal/unpack`), the no-op Windows `nocolor` default and the unused `KeepHijackedConns` and `CloseOnShutdown` server options.
- `golang.org/x/term` dependency and the column-alignment help code, the unused `ssh` config section, and a commented-out block in `config.go`.
- The unused 100 KB buffer pool in `heffalump`: `io.CopyBuffer` never used it because `*bufio.Writer` implements `io.ReaderFrom`. Output is unchanged.
- The `trigger.yml` workflow (it dispatched to the upstream repository) and the Docker Hub publishing job of the release workflow (it pushed to the upstream's Docker Hub and GHCR namespaces).
