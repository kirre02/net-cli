# net-cli

A small HTTP client for the terminal, for testing your APIs. Send one-off requests, run saved requests from a YAML file, or work in an interactive TUI.

The idea is something like Thunder Client, but in the terminal and much simpler.

## Installation

### Homebrew

```bash
brew install kirre02/tap/net-cli
```

### GitHub releases

Download an archive for macOS or Linux from the [releases page](https://github.com/kirre02/net-cli/releases). For example, on Linux (amd64):

```bash
wget https://github.com/kirre02/net-cli/releases/download/0.2.0/net-cli_0.2.0_linux_amd64.tar.gz
tar -xzf net-cli_0.2.0_linux_amd64.tar.gz
sudo mv net-cli /usr/local/bin/
```

### From source

Requires Go (see `go.mod` for the version). The script builds the binary and moves it to `/usr/local/bin`.

```bash
git clone --depth=1 https://github.com/kirre02/net-cli.git
cd net-cli
./install.sh
```

## Usage

### One-off requests

```bash
net-cli get https://jsonplaceholder.typicode.com/posts/10
net-cli post https://jsonplaceholder.typicode.com/posts --body '{"title":"hello"}'
net-cli put https://jsonplaceholder.typicode.com/posts/1 -b '{"title":"updated"}'
net-cli delete https://jsonplaceholder.typicode.com/posts/1
```

The output is the status code followed by the response body. One-off `post` and `put` requests are sent with `Content-Type: application/json`.

### Requests from a config file

Define your requests in `config.yaml`:

```yaml
requests:
  - name: Get posts
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts
    method: GET
    headers:
      - key: Accept
        value: application/json

  - name: Get single post
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts/1
    method: GET
    headers:
      - key: Accept
        value: application/json

  - name: Create post
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts
    method: POST
    headers:
      - key: Content-Type
        value: application/json
    body: |
      {
        "title": "My post",
        "body": "Hello world",
        "userId": 1
      }

  - name: Update post
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts/1
    method: PUT
    headers:
      - key: Content-Type
        value: application/json
    body: |
      {
        "title": "Updated post",
        "body": "New content",
        "userId": 1
      }

  - name: Delete post
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts/1
    method: DELETE
```

Each command runs **all** requests in the file that match its method:

```bash
net-cli get                       # uses ./config.yaml
net-cli post --config api.yaml    # uses another file
```

| Field      | Required | Description                        |
|------------|----------|------------------------------------|
| `name`     | yes      | Label shown in the output          |
| `method`   | yes      | `GET`, `POST`, `PUT` or `DELETE`   |
| `url`      | yes      | Full `http` or `https` URL         |
| `endpoint` | no       | Path appended to `url`             |
| `headers`  | no       | List of `key` / `value` pairs      |
| `body`     | no       | Request body as a string           |

### Interactive TUI (early version)

```bash
net-cli tui
```

Browse stored collections, edit requests, send them and inspect the response body and headers.

| Key                   | Action                                  |
|-----------------------|-----------------------------------------|
| `j` / `k`             | Move down / up                          |
| `h` / `l`             | Switch panel                            |
| `enter`               | Open a collection or edit a field       |
| `s`                   | Send the request (from the request panel) |
| `←` / `→`             | Switch response tabs                    |
| `a` / `e` / `d`       | Add / edit / delete a header            |
| `⌘+S` (macOS), `Super+S` (Linux) | Save changes                 |
| `esc`                 | Back or cancel                          |
| `q`                   | Quit                                    |

Saving requires a terminal that passes the `⌘` / `Super` key through to applications.

Data is stored in a SQLite database, `net-cli/net-cli.db`, in your user config directory (`~/Library/Application Support` on macOS, usually `~/.config` on Linux).

Collections and requests can't be created from the TUI yet, so it starts out empty. To load sample data on macOS, run `net-cli tui` once, quit, and then run this from a clone of the repository (requires `sqlite3`):

```bash
./scripts/seed.sh
```

## Development

```bash
just build   # builds bin/net-cli
just test    # runs the tests
```

## License

See [LICENSE](LICENSE).
