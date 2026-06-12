# serveonce

Tiny HTTP one-shot file server. Binds to `0.0.0.0`, prints reachable URLs,
serves the given file exactly once, then exits. Handy for shipping a single
artifact off a remote box without setting up a full server.

## Install

```sh
go install github.com/tgruben-circuit/serveonce@latest
```

## Use

```sh
serveonce ./path/to/file.pdf
serveonce -port 9000 ./big.iso
```

Output looks like:

```
Serving /abs/path/to/file.pdf
  http://127.0.0.1:8765/file.pdf
  http://192.168.1.95:8765/file.pdf
```

The first successful GET (or HEAD followed by GET) causes the process to
exit. HEAD requests alone do not terminate the server.

## License

MIT. See [LICENSE](LICENSE).
