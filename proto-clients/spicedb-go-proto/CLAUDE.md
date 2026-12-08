# spicedb-go-proto

This is the Go proto client for SpiceDB. During the prototype its protocol
packages alias the pinned authzed-go bindings.

## What to do

1. Read DESIGN.md — it specifies exactly what code to add beyond the buf output
2. Only add code specified in the DESIGN.md manifest — nothing extra
3. Use `mage gen` to refresh the aliases under `gen/`. See DESIGN.md for
   the transition back to Buf generation at release.
4. Mark deprecated proto methods with `// Deprecated:` comments
5. Run `go test ./...` after making changes

## File layout

- `gen/` — generated authzed-go aliases
- `cmd/authzed-go-bridge` — alias bridge generator for authzed-go
- `client.go` — Client struct, constructor, options
- `types.go` — re-exported proto types
- `client_test.go` — tests
