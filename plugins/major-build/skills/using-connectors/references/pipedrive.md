# Major Platform Resource: Pipedrive

Pipedrive is a proxy-only resource — every call goes through Major's HTTP proxy to the Pipedrive API (`https://api.pipedrive.com`). There is **no typed `pipedrive_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/v1/deals`; the proxy joins it to `https://api.pipedrive.com`.

Pipedrive has two API versions on the same host: v1 under `/v1/...` and v2 under `/api/v2/...`. Use v2 where an endpoint exists there (deals, persons, organizations, activities, products, pipelines, stages) and v1 for the rest (fields, notes, users, files, item search).

The connection is one user's personal API token. It sees and changes exactly what that user can in their Pipedrive company.

**Security**: Never set the `x-api-token` or `Authorization` header and never add an `api_token` query parameter — the proxy injects the token. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Pipedrive-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper. Pass **leading-slash paths** instead of a full URL.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.PIPEDRIVE_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Find a person by email
const searchRes = await proxyFetch(
  `/v1/persons/search?term=${encodeURIComponent("jane@acme.com")}&fields=email&exact_match=true&limit=10`,
);
if (!searchRes.ok) throw new Error(`Pipedrive ${searchRes.status}: ${await searchRes.text()}`);
const { data } = await searchRes.json(); // data.items[].item

// Create a deal
const dealRes = await proxyFetch("/v1/deals", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ title: "Acme renewal", value: 12000, currency: "USD", person_id: 123, stage_id: 4 }),
});
if (!dealRes.ok) throw new Error(`Pipedrive ${dealRes.status}: ${await dealRes.text()}`);
const deal = (await dealRes.json()).data;

// List every open deal (v1 offset pagination)
async function listOpenDeals() {
  const deals = [];
  let start = 0;

  while (true) {
    const res = await proxyFetch(`/v1/deals?status=open&start=${start}&limit=500`);
    if (!res.ok) throw new Error(`Pipedrive ${res.status}: ${await res.text()}`);

    const page = await res.json();
    deals.push(...(page.data ?? []));

    const pagination = page.additional_data?.pagination;
    if (!pagination?.more_items_in_collection) {
      return deals;
    }

    start = pagination.next_start;
  }
}
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `PIPEDRIVE_RESOURCE_ID` is the UUID of the connected Pipedrive resource.
- **Always pass a leading-slash path.** The proxy only allows `api.pipedrive.com`; the company host (`<company>.pipedrive.com`) is rejected.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `x-api-token` header or an `api_token` query parameter — the proxy injects the token.

## Common Pipedrive endpoints

| What                       | Method | Path                                                                              |
| -------------------------- | ------ | --------------------------------------------------------------------------------- |
| Current user and company   | GET    | `/v1/users/me`                                                                    |
| List deals                 | GET    | `/v1/deals?status=open&start=0&limit=500` or `/api/v2/deals?limit=500&cursor=…`   |
| Get / create / update deal | GET / POST / PUT | `/v1/deals/{id}`, `/v1/deals` (v2 updates use `PATCH /api/v2/deals/{id}`) |
| Search deals               | GET    | `/v1/deals/search?term=…&fields=title,custom_fields&exact_match=false&limit=20`   |
| List / create persons      | GET / POST | `/v1/persons`                                                                 |
| Search persons             | GET    | `/v1/persons/search?term=…&fields=email,phone,name&limit=10`                      |
| Organizations              | GET / POST | `/v1/organizations`, `/v1/organizations/search?term=…`                        |
| Activities                 | GET / POST | `/v1/activities` (`subject`, `type`, `due_date`, `deal_id`, `person_id`)      |
| Notes                      | GET / POST | `/v1/notes` (`content`, plus `deal_id`, `person_id` or `org_id`)              |
| Pipelines and stages       | GET    | `/v1/pipelines`, `/v1/stages?pipeline_id=…`                                       |
| Field definitions          | GET    | `/v1/dealFields`, `/v1/personFields`, `/v1/organizationFields`                    |
| Search everything          | GET    | `/v1/itemSearch?term=…&item_types=deal,person,organization`                       |

## Tips

- **Responses are wrapped**: `{ success, data, additional_data }`. The record or list is in `data`; a `success: false` body carries `error`.
- **Pagination differs by version**: v1 uses `start` + `limit` (max 500) and reports `additional_data.pagination.more_items_in_collection` and `next_start`. v2 uses `cursor` + `limit` and returns `additional_data.next_cursor`.
- **Custom fields are keyed by a 40-character hash**, not their label. Read `/v1/dealFields` (or `personFields`, `organizationFields`) once to map label → `key`, and for option fields, label → option `id`.
- **Search terms need at least 2 characters** (1 with `exact_match=true`). `fields` limits which fields are matched; searching `custom_fields` only matches text-like custom fields.
- **Moving a deal** is an update: set `stage_id` (and `status` to `won` or `lost`, with `lost_reason`).
- **Rate limits**: a `429` means the token's budget or burst limit is used up. Read the `x-ratelimit-reset` response header and wait; don't retry in a loop.
- **Errors**: `401` bad or revoked token (reconnect with a new one); `403` the token's user lacks permission for that record or feature; `404` wrong id, or a v2 path used for an endpoint that only exists in v1.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.

**Docs**: [Pipedrive API Reference](https://developers.pipedrive.com/docs/api/v1)
