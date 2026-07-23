# riptide-example-extension-sidecar

Public starter for a Riptide **BidSource** sidecar: a gRPC server implementing
`riptide.ext.v1.ExtensionService` (`Describe` / `Health` / `Invoke`).

Docs: [Extensions](https://riptide.adwave.com/docs/extensions) · Agent paste prompt: [PROMPT.md](./PROMPT.md)

## Generate stubs (first time / after proto edits)

```sh
buf dep update
buf generate
go mod tidy
```

Generated code lands under `gen/riptide/ext/v1/`.

## Run

```sh
go test ./...
go run . -addr 127.0.0.1:50051
```

The process prints `LISTENING <addr>` once bound.

## Wire shape

`Invoke` with `method = "GetBids"` and a JSON payload:

```json
{
  "request_id": "req-1",
  "tenant_id": "018f0000-0000-7000-8000-000000000001",
  "media": "video",
  "max_duration_sec": 30,
  "floor_cpm": "1.5000"
}
```

This sample bids `floor_cpm + 1.0000` on video/audio with a positive max duration; otherwise it
returns no bids. A slow or crashed sidecar is skipped by the host; it must not panic the request path.

## Notes

- Proto here is a public teaching copy of the platform extension contract. Prefer regenerating from
  your licensed contract package when you have a customer checkout.
- Enricher sidecars use the same `ExtensionService` with `method = "Enrich"`; fork this repo and
  change `Describe.kind` plus the Invoke payload handlers.
