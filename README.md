# FX

FX serves frames and named outputs for the
[Pathless shell](https://github.com/timefactoryio/pathless). The module does
not import Pathless or serve the shell.

## Usage

```go
server := fx.NewFx("https://app.example")
if _, err := server.Frame("home.html", true); err != nil {
	log.Fatal(err)
}
if _, err := server.Input("./assets", true); err != nil {
	log.Fatal(err)
}
if err := server.Start(); err != nil {
	log.Fatal(err)
}
```

Pass the public Pathless shell origin to `NewFx`, not the FX server's URL.
Call `Start()` once after registration. It snapshots the payloads, encodes and
gzips them, and serves GET requests on port `1001`. Frames are served at `/`;
named outputs are served at `/<name>`.

## Frames and outputs

`Frame(source)` loads HTML without registering it. To supply template values,
set dot-prefixed metadata keys such as `.title` on the returned frame and pass
it to `Frames(frame)`. `Frame(source, true)` renders and registers immediately.
Templates insert metadata verbatim and remove the dot-prefixed keys after
rendering. Use only trusted values. Template errors panic during registration.

`Input(source)` loads a file, directory, or HTTP URL. `Input(source, true)`
also registers it as an output. HTTP inputs use the last segment of the final
URL's path without its file extension. A root URL uses the hostname without
the port.

`Output(input)` registers an input under its first entry's name, replacing
any previous input with that name. It panics if the first entry has no name.
`Output()` returns the live map without registering anything. Treat the map
and registered inputs as read-only.
