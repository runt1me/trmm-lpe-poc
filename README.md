# Windows lab markers

Small, single-purpose Windows marker binaries for authorized lab validation.
Each binary writes its output to a local file and exits.

## Markers

- `markers/file` — writes a timestamped marker file.
- `markers/admin` — adds the account supplied as its first argument to the local Administrators group and records the result. It defaults to `labuser`.
- `markers/privs` — runs `whoami /priv` and records the output.

## Build

From the repository root:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -o file-marker.exe ./markers/file
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -o admin-marker.exe ./markers/admin
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -o privs.exe ./markers/privs
```

The source is limited to marker behavior. It contains no exploit code or target-specific details.
