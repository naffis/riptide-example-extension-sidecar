# Agent prompt (BidSource sidecar starter)

Copy this into your coding agent, then append your goal.

```
Clone https://github.com/naffis/riptide-example-extension-sidecar (or use examples/public/extension-sidecar in a Riptide checkout).

Build or extend a Riptide BidSource gRPC sidecar:
- Implement riptide.ext.v1.ExtensionService: Describe, Health, Invoke.
- Describe MUST declare kind EXTENSION_KIND_BID_SOURCE, version, entitlement, latency budget.
- Invoke method "GetBids" with JSON payload {request_id, tenant_id, media, min_duration_sec, max_duration_sec, floor_cpm, ...}.
- Return JSON {bids:[{id,cpm,currency,advertiser_domain,ad_markup,duration_sec}]}; empty bids = no fill.
- CPM is a decimal string with 4 decimal places, never float64.
- Honor context cancellation; a slow or crashed sidecar is skipped by the host and does not take down serve.
- Keep secrets out of code; use env vars for any credentials.

Regenerate stubs after proto edits: `buf dep update && buf generate`

My goal:
(describe bidding behavior)
```

Full platform prompt (all extension surfaces): https://riptide.adwave.com/docs/extensions
