# goserve

A very simple single-file webserver in Go. Serves a directory listing, a custom folder, or an index file as fallback for `/`.

## Build

```sh
go build -o goserve .
```

## Usage

```sh
./goserve [flags]
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--folder` | `www` | Directory to serve files from |
| `--index` | *(empty)* | File to serve at `/`, resolved **relative to `--folder`** (other paths still served from `--folder`) |
| `--port` | `8080` | Port to listen on |
| `--log` | *(empty)* | Log file path (empty = stdout) |

### Examples

```sh
# Serve ./www on port 8080 (default)
./goserve

# Serve ./www on a custom port
./goserve --port 3000

# Serve a different directory
./goserve --folder /path/to/files

# Serve home.html at / (looked up in ./www/, the default folder)
./goserve --index home.html

# Serve main.html at / (looked up in ./public/)
./goserve --folder ./public --index main.html --port 9000

# Log to a file instead of stdout
./goserve --log access.log

# Log to file with all options
./goserve --folder ./public --index index.html --port 8080 --log server.log
```

## Behavior

- **Default mode** (no `--index`): Uses Go's `http.FileServer`. If `index.html` exists in the folder, it is served at `/`. Otherwise a directory listing is shown.
- **Index mode** (`--index file.html`): The specified file is served at `/`. The path is resolved **relative to `--folder`** — e.g. `--folder /srv/data --index home.html` looks for `/srv/data/home.html`. All other paths are served normally from `--folder`. If the index file is not found inside `--folder`, the server exits with an error.
- **Logging**: Each request logs `METHOD PATH STATUS DURATION` (e.g. `GET /file.txt 200 1.2ms`).

## Requirements

- Go 1.21+
