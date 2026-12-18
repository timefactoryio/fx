# FX

FX prepares and serves frames, resource collections, and actions for the
[Pathless shell](https://github.com/timefactoryio/pathless). The module does
not import Pathless or serve the shell.

Create a circuit with `fx.NewFx()`. Load and register HTML with `Frame`
and `Frames`, resources with `Input` and `Output`, and bodyless callbacks
with `Post`. Finish registration before calling `Start`, which snapshots
the routes and payloads, then blocks while serving on port `1001`. It returns
an error if the server stops or cannot start.

`Start("https://app.example")` permits that exact shell origin in CORS
responses and on requests to POST actions with an `Origin` header. Use the
public shell origin, not the circuit's own URL. Passing an empty origin grants
no cross-origin reads and rejects POSTs with an `Origin` header. Requests
without that header can still reach POST actions; protect privileged
actions independently.
