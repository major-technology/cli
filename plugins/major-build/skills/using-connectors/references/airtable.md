# Major Platform Resource: Airtable

Airtable is a proxy-only resource — every call goes through Major's HTTP proxy to the Airtable Web API (`https://api.airtable.com/v0`). There is **no typed `airtable_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/meta/bases`; the proxy joins it to `https://api.airtable.com/v0`.

The connection is a personal access token the customer created in Airtable. What you can reach is what that token was granted: its **scopes** (usually `data.records:read`, `data.records:write`, `schema.bases:read`) and its **bases**. A `403` or a `404` on a base that exists means the token lacks the scope or the base: tell the user to add it to the token at airtable.com/create/tokens. No reconnect is needed; the change applies at once.

**Security**: Never set the `Authorization` header — the proxy injects it. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Airtable-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

**Start with the schema.** Before reading or writing records, call `GET /meta/bases` to find the base, then `GET /meta/bases/{baseId}/tables` for its tables, field names, field types and views. Field names are case-sensitive and must match exactly.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper. Pass **leading-slash paths** instead of a full URL.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.AIRTABLE_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

const BASE_ID = "appXXXXXXXXXXXXXX";
const TABLE_ID = "tblXXXXXXXXXXXXXX"; // prefer table IDs: names break when a table is renamed

// List every record in a view, following the offset cursor
async function listAllRecords(filterByFormula?: string) {
  const records = [];
  let offset: string | undefined;

  do {
    const params = new URLSearchParams({ pageSize: "100", view: "Grid view" });
    if (filterByFormula) params.set("filterByFormula", filterByFormula);
    if (offset) params.set("offset", offset);

    const res = await proxyFetch(`/${BASE_ID}/${TABLE_ID}?${params}`);
    if (!res.ok) throw new Error(`Airtable ${res.status}: ${await res.text()}`);

    const page = await res.json();
    records.push(...page.records);
    offset = page.offset;
  } while (offset);

  return records;
}

// Get one record
const record = await proxyFetch(`/${BASE_ID}/${TABLE_ID}/${recordId}`);

// Create up to 10 records
await proxyFetch(`/${BASE_ID}/${TABLE_ID}`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    records: [{ fields: { Name: "Acme", Status: "Lead" } }],
    typecast: true,
  }),
});

// Update up to 10 records (PATCH changes only the fields given)
await proxyFetch(`/${BASE_ID}/${TABLE_ID}`, {
  method: "PATCH",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ records: [{ id: recordId, fields: { Status: "Customer" } }] }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `AIRTABLE_RESOURCE_ID` is the UUID of the connected Airtable resource.
- **Always pass a leading-slash path.** The proxy only allows `api.airtable.com`.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common Airtable endpoints

| What                     | Method | Path                                                                         |
| ------------------------ | ------ | ---------------------------------------------------------------------------- |
| Token's user and scopes  | GET    | `/meta/whoami`                                                               |
| List bases               | GET    | `/meta/bases` (page with `offset`)                                           |
| Base schema              | GET    | `/meta/bases/{baseId}/tables`                                                |
| List records             | GET    | `/{baseId}/{tableIdOrName}?pageSize=100&view=…&filterByFormula=…&offset=…`   |
| List records (long query)| POST   | `/{baseId}/{tableIdOrName}/listRecords` with the same options as a JSON body |
| Get a record             | GET    | `/{baseId}/{tableIdOrName}/{recordId}`                                       |
| Create records (≤10)     | POST   | `/{baseId}/{tableIdOrName}` with `{ records: [{ fields }], typecast? }`      |
| Update records (≤10)     | PATCH  | `/{baseId}/{tableIdOrName}` with `{ records: [{ id, fields }] }`             |
| Upsert records (≤10)     | PATCH  | same, with `{ performUpsert: { fieldsToMergeOn: ["Email"] }, records: [{ fields }] }` |
| Delete records (≤10)     | DELETE | `/{baseId}/{tableIdOrName}?records[]=rec1&records[]=rec2`                    |

## Tips

- **IDs carry a type prefix**: `app` base, `tbl` table, `fld` field, `viw` view, `rec` record, `usr` user. Prefer IDs over names in paths; URL-encode a table name if you must use one (`encodeURIComponent("Sales Leads")`).
- **Pagination is a cursor**: a list response has `records` and, when there is more, `offset`. Pass `offset` back unchanged on the next call; `pageSize` is at most 100, and `maxRecords` caps the total.
- **Empty fields are omitted** from `fields`, so a missing key means empty, not an unknown field.
- **`filterByFormula`** takes an Airtable formula, URL-encoded: `{Status} = 'Done'`, `AND({Owner} = 'Ana', NOT({Closed}))`, `IS_AFTER({Due}, TODAY())`. `sort` uses `sort[0][field]=Name&sort[0][direction]=desc`; `fields[]=Name&fields[]=Email` limits the columns returned.
- **Writes take at most 10 records per request**; batch larger writes in chunks of 10. `typecast: true` converts strings to the field's type and creates missing select options.
- **PATCH vs PUT**: PATCH updates only the fields given; PUT clears every field not given. Use PATCH unless the user asks to replace the record.
- **Rate limit**: 5 requests per second per base. A `429` means wait 30 seconds before retrying; don't retry in a loop. Fetch a whole view with paging rather than one request per record.
- **Errors**: `422` (`INVALID_REQUEST_UNKNOWN`, `UNKNOWN_FIELD_NAME`, `INVALID_VALUE_FOR_COLUMN`) means the request doesn't match the schema — re-read the base schema. `403 INVALID_PERMISSIONS_OR_MODEL_NOT_FOUND` means the token lacks the scope or the base.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.

**Docs**: [Airtable Web API Reference](https://airtable.com/developers/web/api/introduction)
