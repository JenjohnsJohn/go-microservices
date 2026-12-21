# go-microservices

Bound retries across an inventory service boundary.

## Run and test

Use a clean checkout. CI runs the same commands.

```sh
go test -race ./...
```

## Example

Run `go run .` to see a synthetic unavailable response followed by success. Supply a context-aware read function to ReadStock. Only ErrUnavailable permits a retry.

## Limitations

Read-only calls only. The simulation has no transport or backoff. Add deadlines and jitter to a real client.

[Contribute](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT](LICENSE)
