# strx

![*Asterix und das Atomkraftwerk*](https://beyondnuclearinternational.org/wp-content/uploads/2018/12/asterix-slider.png)

Database-free URL shortener for Tailscale. It supports three operations:

1. **Creating a new alias:** Allows users to create a short alias for a URL. If no alias is provided, a random one is generated.
2. **Resolving an alias:** Redirects users to the original URL when they access the alias.
3. **Displaying all aliases:** Lists all stored aliases and their corresponding URLs.

## Install

```console
$ go install github.com/lukasschwab/strx@latest
```

## Run

```console
$ strx --port 3000
```

By default, aliases are stored as flat files in your user config directory (e.g. `~/.config/strx/`).

Run `strx --version` to print JSON build information without starting the
server or opening the alias store.

## API

1. `GET /` Display All Aliases

    Returns a JSON object containing all stored aliases and their corresponding URLs.

    Example Response:

    ```json
    {
        "example": "https://example.com",
        "example2": "https://example.com"
    }
    ```

2. `POST /create` Create a New Alias

    Creates a new alias for a given URL. If no alias is provided, a random one is generated.
    The alias `version` is reserved and returns HTTP 400.

    Request Body:

    ```json
    {
        "url": "https://example.com",
        "alias": "example" // Optional
    }
    ```

    Example Request:

    ```bash
    curl -X POST http://localhost:3000/create \
        -H "Content-Type: application/json" \
        -d '{"url":"https://example.com","alias":"example"}'
    ```

    Example Response:

    ```json
    {
        "alias": "example",
        "url": "https://example.com"
    }
    ```

3. `GET /:alias` Resolve an Alias

    Redirects to the URL associated with the given alias.

    Example: Visiting `http://localhost:{strx port}/example` in your browser will redirect to `https://example.com`.

4. `GET /version` Display Build Information

    Returns the same JSON as `strx --version`: `go` (Go version), `path`
    (build package path), and `settings` (a string-to-string map). For
    VCS-stamped builds, `settings["vcs.revision"]` contains the full Git
    commit SHA. The response is marked `Cache-Control: no-store`.

    If your Pi already has a `version` alias, rename its file in the alias
    store before upgrading so the link remains reachable at its new name.
    strx won't rename or delete the file; `/version` now serves build
    information instead of redirecting to that alias.
