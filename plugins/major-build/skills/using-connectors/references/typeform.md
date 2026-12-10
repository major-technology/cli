# Major Platform Resource: Typeform

Typeform is a proxy-only resource — every call goes through Major's HTTP proxy to Typeform's REST API (`https://api.typeform.com`). There is **no typed `typeform_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/forms/{form_id}/responses`; the proxy joins it to `https://api.typeform.com`.

The connection is a personal access token that an admin pasted into Major. It acts as its Typeform user, limited to the scopes chosen when the token was created (for example `forms:read`, `responses:read`, `workspaces:read`). A `403` means the token lacks the scope for that call or its user cannot see the form: tell the user which scope is missing. A `401` means the token was revoked: an admin must paste a new one on the connector in Major.

**Security**: Never set the `Authorization` header — the proxy injects it. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Typeform-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

Pass `body` as JSON (`{ "title": "..." }`), never as a JSON-encoded string.

See [using-http-proxy](http-proxy.md) for the full proxy reference.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper. Pass **leading-slash paths** instead of a full URL.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.TYPEFORM_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Latest responses to a form, newest first
const res = await proxyFetch(
  `/forms/${formId}/responses?page_size=100&sort=submitted_at,desc&since=2026-12-01T00:00:00Z`,
);
if (!res.ok) throw new Error(`Typeform ${res.status}: ${await res.text()}`);
const { items, total_items } = await res.json();

// Question titles, to label each answer by its field id
const form = await (await proxyFetch(`/forms/${formId}`)).json();
const titles = Object.fromEntries(
  form.fields.map((f: { id: string; title: string }) => [f.id, f.title]),
);
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `TYPEFORM_RESOURCE_ID` is the UUID of the connected Typeform resource.
- **Always pass a leading-slash path.** The proxy only allows `https://api.typeform.com/...`.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common Typeform endpoints

| What                       | Method | Path                                                                 |
| -------------------------- | ------ | -------------------------------------------------------------------- |
| Connected user             | GET    | `/me`                                                                |
| Workspaces                 | GET    | `/workspaces`                                                        |
| Forms                      | GET    | `/forms?page=1&page_size=200&search=...&workspace_id=...`            |
| Get a form (its questions) | GET    | `/forms/{form_id}`                                                   |
| Responses                  | GET    | `/forms/{form_id}/responses?page_size=1000&since=...&until=...`      |
| Delete responses           | DELETE | `/forms/{form_id}/responses?included_response_ids=id1,id2`           |
| Create a form              | POST   | `/forms` with the full form definition                               |
| Replace a form             | PUT    | `/forms/{form_id}` with the full form definition                     |
| Update part of a form      | PATCH  | `/forms/{form_id}` with a JSON Patch array (`[{ op, path, value }]`) |
| Delete a form              | DELETE | `/forms/{form_id}`                                                   |
| Webhooks on a form         | GET    | `/forms/{form_id}/webhooks`                                          |

## Tips

- **Answers point at questions by field.** Each response's `answers[]` carries `field.id`, `field.ref` and `type`; the value sits under the key named by `type` (`text`, `email`, `number`, `boolean`, `date`, `url`, `file_url`, `phone_number`, `choice.label`, `choices.labels`). Read question titles from `GET /forms/{form_id}` `fields[]` and join on `field.id` (or `ref`, which stays stable across edits).
- **Unanswered questions are absent** from `answers[]`, not null. Hidden fields are in `hidden`, scores in `calculated.score`.
- **Paginating responses**: there is no `page` param. Sort by `submitted_at` and pass the last item's `token` as `before` (descending) or `after` (ascending) for the next page; stop when `items` is empty. `since`/`until` take ISO 8601 timestamps (UTC). Past 1000 responses, page this way or narrow with `since`/`until`.
- **Completed vs partial**: responses default to completed submissions; `response_type=partial,completed` also returns partial ones. The `completed` param is deprecated.
- **Very recent responses lag**: submissions from roughly the last 30 minutes may not be returned yet. For real-time handling use a webhook instead of polling.
- **Paginating forms**: `page` + `page_size` (at most 200); `page_count` says how many pages there are.
- **PUT replaces the whole form** — any field you omit is deleted along with its responses. Use PATCH for small changes, or GET the form, edit it and PUT it back.
- **Find text in responses** with `query=...`; limit returned answers with `fields=field_id1,field_id2`.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status`; error details are in `description` and `details[]`.
- **Rate limit**: 2 requests per second per account. A `429` means back off; don't fetch one response or form per call in a loop.

**Docs**: [Typeform API Reference](https://www.typeform.com/developers/get-started/)
