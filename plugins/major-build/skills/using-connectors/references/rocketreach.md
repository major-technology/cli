# Major Platform Resource: RocketReach

RocketReach is a proxy-only resource — every call goes through Major's HTTP proxy to the RocketReach v2 API (`https://api.rocketreach.co/api/v2`). There is **no typed `rocketreach_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/person/lookup`; the proxy joins it to `https://api.rocketreach.co/api/v2`.

The connection is the customer's RocketReach API key. What you can do is what their plan allows: lookups spend the account's **export credits**, and every endpoint has per-plan rate limits.

**Security**: Never set the `Api-Key` or `Authorization` header — the proxy injects the key. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no RocketReach-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

**Credits are real money.** Person lookup, bulk lookup and company lookup spend the customer's credits. Search first (it returns profile IDs without contact info), confirm with the user which people to look up, then look up by `id`. Never look up a whole search page in a loop without the user asking for it. `GET /account/` shows remaining credits and limits.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper. Pass **leading-slash paths** instead of a full URL.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.ROCKETREACH_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Search people (no contact info returned; use the ids to look up)
const searchRes = await proxyFetch("/person/search", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    query: { current_title: ["VP Sales"], current_employer: ["Acme"] },
    start: 1,
    page_size: 25,
  }),
});
if (!searchRes.ok) throw new Error(`RocketReach ${searchRes.status}: ${await searchRes.text()}`);
const results = await searchRes.json(); // profile summaries with ids

// Look up one person (spends an export credit) and poll until complete
async function lookupPerson(id: number) {
  const res = await proxyFetch(`/person/lookup?id=${id}`);
  if (!res.ok) throw new Error(`RocketReach ${res.status}: ${await res.text()}`);

  let profile = await res.json();
  for (let i = 0; i < 10 && profile.status !== "complete"; i++) {
    await new Promise((r) => setTimeout(r, 3000));
    const status = await proxyFetch(`/person/checkStatus?ids=${id}`);
    [profile] = await status.json();
  }

  return profile; // emails, phones, current_title, current_employer, linkedin_url, ...
}

// Company by domain
const company = await proxyFetch(`/company/lookup/?domain=${encodeURIComponent("acme.com")}`);
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `ROCKETREACH_RESOURCE_ID` is the UUID of the connected RocketReach resource.
- **Always pass a leading-slash path.** The proxy only allows `api.rocketreach.co`.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Api-Key` header — the proxy injects it.

## Common RocketReach endpoints

Paths are exact: some have a trailing slash and some don't.

| What                      | Method | Path                                                                                          | Credits        |
| ------------------------- | ------ | --------------------------------------------------------------------------------------------- | -------------- |
| Account, credits, limits  | GET    | `/account/`                                                                                   | none           |
| Search people             | POST   | `/person/search` with `{ query, start, page_size, order_by }`                                 | search quota   |
| Look up a person          | GET    | `/person/lookup?id=…` (or `name`+`current_employer`, `linkedin_url`, `email`)                  | export credit  |
| Poll lookup status        | GET    | `/person/checkStatus?ids=…` or `?rr_request_id=…`                                             | none           |
| Bulk lookup (≤100)        | POST   | `/bulkLookup` with `{ queries: [...], webhook_id? }` — needs a webhook configured             | export credits |
| Search companies          | POST   | `/searchCompany` with `{ query, start, page_size }`                                           | search quota   |
| Look up a company         | GET    | `/company/lookup/?domain=…` (or `id`, `linkedin_url`, `name`, `ticker`)                        | export credit  |
| Verify an email           | POST   | `/email/verify/` with `{ email }`                                                             | verify credit  |

## Tips

- **Search filters are arrays**: `query: { current_title: ["CTO"], current_employer: ["Acme"], location: ["San Francisco"] }`. `start` counts from 1 (max 10000); `page_size` is at most 100.
- **Lookups can be asynchronous**: a profile's `status` is `complete`, `searching`, `progress`, `waiting`, `not queued` or `failed`. Anything but `complete` means poll `/person/checkStatus` (every few seconds, with a cap) — don't re-call `/person/lookup`, which can spend another credit. The lookup's `RR-Request-ID` response header works as `rr_request_id`.
- **Prefer `id` from a search** over name + employer for lookups; it is exact and avoids wasted credits on the wrong person.
- **Rate limits**: 10 requests/second globally, plus per-plan per-minute/hour/day limits (lowest plan: 15 searches or lookups per minute). A `429` carries `Retry-After` in seconds; wait that long, don't retry in a loop.
- **Errors**: `401` bad key (reconnect with a new key); `402` past due or out of lookup credits; `403` from search/lookup also means credits ran out — tell the user, don't retry.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.

**Docs**: [RocketReach API Reference](https://docs.rocketreach.co/reference)
