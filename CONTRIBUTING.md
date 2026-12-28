# contributing to tapa

keep it small, keep it boring, keep it linux-only. if a patch needs three new abstractions to move a bar on a screen, i'm probably not going to merge it.

## before you send a pr

```sh
gofmt -w .
go vet ./...
go test -race ./...
go build -o tapa ./cmd/tapa
```

if any of those fail, fix them before opening the pr. i'd rather not spend my evening being your ci runner.

## what i care about

- don't touch the keycode bytes (`buf[18:20]`). tapa only needs to know *when* a key was pressed, never *which* key.
- don't add new dependencies unless you have a genuinely good reason.
- comment *why*, not *what*. i can read go.
- **no ai-generated pull requests.** read [AI_POLICY.md](AI_POLICY.md) first, i mean it.
