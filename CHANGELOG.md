# Changelog

This fork starts from upstream [yunginnanet/HellPot](https://github.com/yunginnanet/HellPot) at commit `0ba62c9`.

Kept identical to upstream unless an entry below says otherwise: configuration keys and defaults, the log structure (JSON keys, levels, messages, field order), the HTTP behavior, and the Docker image layout (`/app`, `/config`, `/logs`, port `8080`, entrypoint).

## v1.0.7 (2026-12-22)

### Fixed

- Docker: a root owned `/logs` holding anything besides `HellPot*` files (`.gitkeep`, `lost+found`, a subfolder) left HellPot without a log file (v1.0.6). The file is now opened before root is dropped.
- `--debug=false`, `--trace=false`, `--nocolor=false` were accepted and did nothing; they are now refused.

### Changed

- Docker: only the current log file is given to `PUID`. The log directory and older log files keep their owner. A unix socket placed in `/logs` needs that directory to belong to `PUID`.

## v1.0.6 (2026-12-22)

### Changed

- The trap is now announced as `Content-Type: text/html; charset=utf-8` (it was `text/plain`).
- An unreadable or negative `performance.max_conns_per_ip` or `performance.max_workers` stops HellPot with a message. It used to count as `0`, which turns the limit off.
- Command line: `--config=file` now works. An unknown option or a stray argument stops HellPot; it used to be ignored.
- Docker: only `HellPot*` files are given to `PUID`. The log directory itself is given away only when it holds nothing else; otherwise HellPot warns and leaves it alone. v1.0.5 changed the owner of everything in the directory.

### Fixed

- The markov stream still started over every 4 KB (the same `<!DOCTYPE ...` opening about 250 times per MiB): the v1.0.4 fix only removed the repeated `<html>` wrapper. The position in the chain is now kept. Generating the text costs more CPU per byte than before. Go API: `MarkovMap.Read` is replaced by `MarkovMap.Reader()`.
- A path written with a leading slash (`/wp-login.php`) was registered as `//wp-login.php` and trapped nobody.
- The start-up banner showed a wrong version for two digit numbers (`1.0.10` shown as `1.0.1`).
- `.gitignore` ignored new files in `cmd/HellPot/`.
- README: the nginx example lets nginx buffer the endless response to disk; it now sets `proxy_buffering off`.
- README: Docker user, requests per connection, IPv4 only listening, unix socket ownership in Docker.

## v1.0.5 (2026-12-02)

- `debug = false` and `trace = false` now hide the debug and trace lines. They used to be written anyway, because the global level was only ever raised. This removes lines from the logs of installs that had both settings off, including the fasthttp debug messages (HTTP 429 refusals).
- Docker: the image starts as root only to give `/logs` to `PUID`:`PGID` (new environment variables, default `65532`), then runs as that user. With `cap_drop: [ALL]`, add `cap_add: [CHOWN, SETUID, SETGID]`; without them HellPot warns and stays root. Unix socket users: the socket directory must belong to `PUID`, or set `PUID=0`.

## v1.0.4 (2026-12-01)

- Docker image runs as the non-root user `65532` (`distroless/static-debian13:nonroot`). If the log file cannot be created, HellPot warns and logs to the console only instead of exiting.
- Empty or padded items in list options are dropped or trimmed. An empty user agent match was found in every request, so every visitor got a 404.
- The markov stream no longer repeats the `<html>` wrapper, and `WriteHell` returns the client error.
- An invalid `http.unix_socket_permissions` now stops HellPot (it left the socket with mode 0).
- Removed the `git.tcp.direct/kayos/common` dependency and dead code.

## v1.0.3 (2026-11-10)

- A configuration file that exists but fails to parse is no longer overwritten with the defaults.
- With `-c`, the built-in defaults now apply to the missing keys.
- List options set by environment variable are read as comma separated lists (they came out empty).
- `--help` prints the usage instead of starting the server.
- All GitHub Actions are pinned to a commit SHA. `klauspost/compress` 1.20.2 (GO-2026-6865).
- Removed `golang.org/x/term` and the unused `ssh` config section.

## v1.0.2 (2026-10-26)

- 32-bit builds no longer panic when printing the banner.
- `robots.txt` has one `Disallow:` line per configured path.
- Release workflow: action pinned to a commit SHA, no manual trigger.
- Removed the unused buffer pool and `buffsize` parameter of `NewHeffalump` (Go API change).

## v1.0.1 (2026-10-04)

- Release workflow can upload the binaries (`contents: write`).

## v1.0.0 (2026-10-04)

- Go modules updated (fasthttp 1.74.0, zerolog 1.35.1, koanf 2.3.7); module renamed to `github.com/SirTerrific/HellPot`; Go 1.26.0 or newer.
- Two log *texts* differ, both from the updated fasthttp: `END_ON_ERR` reports `fasthttputil: connection closed`, and the non-GET line reads `fasthttp: non-get request received`.
- New `performance.max_conns_per_ip` setting (default `10`, the value that was hard-coded; `0` = unlimited). Behind a reverse proxy all clients share the proxy's IP.
- Docker image published to `ghcr.io/sirterrific/hellpot` (`linux/amd64`, `linux/arm64`), rebuilt on pushes to `main`, `v*` tags and weekly. Release binaries embed the tag name.
- Unix socket mode now uses the configured server (`Server` header, timeouts, GET only) instead of a default fasthttp server.
- `robots.txt` no longer uses its content as a format string.
- Documentation in English and French, first unit test, `govulncheck` in CI, upstream publishing workflows removed.
