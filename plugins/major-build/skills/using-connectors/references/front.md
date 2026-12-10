# Major Platform Resource: Front

Front is a proxy-only resource — every call goes through Major's HTTP proxy to Front's Core API (`https://api2.frontapp.com`). There is **no typed `front_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/conversations`; the proxy joins it to `https://api2.frontapp.com`.

The connection is the customer's own Front app, authorized by a Front admin for the whole company. What you can reach is what that app was granted in Front (namespaces: global, shared, private resources; permissions: read, write, delete, send). A `403` means the app lacks that permission: tell the user an admin must add it to the app in Front (Settings → Company → Developers) and reconnect the connector in Major.

**Security**: Never set the `Authorization` header — the proxy injects it. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Front-specific MCP tools.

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
  resourceId: process.env.FRONT_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Open conversations, newest first
const res = await proxyFetch("/conversations?q[statuses][]=assigned&q[statuses][]=unassigned&limit=50");
if (!res.ok) throw new Error(`Front ${res.status}: ${await res.text()}`);
const { _results: conversations, _pagination } = await res.json();

// Search conversations (Front search syntax, URL-encoded into the path)
const search = await proxyFetch(`/conversations/search/${encodeURIComponent("is:open tag:urgent")}`);

// Messages in a conversation
const messages = await proxyFetch(`/conversations/${conversationId}/messages`);

// Add an internal comment
await proxyFetch(`/conversations/${conversationId}/comments`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ body: "Escalated to engineering." }),
});

// Archive a conversation
await proxyFetch(`/conversations/${conversationId}`, {
  method: "PATCH",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ status: "archived" }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `FRONT_RESOURCE_ID` is the UUID of the connected Front resource.
- **Always pass a leading-slash path.** The proxy only allows `api2.frontapp.com`; a company host such as `https://acme.api.frontapp.com/...` is rejected.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common Front endpoints

| What                         | Method | Path                                                              |
| ---------------------------- | ------ | ----------------------------------------------------------------- |
| Connected company            | GET    | `/me`                                                             |
| List conversations           | GET    | `/conversations?q[statuses][]=assigned&limit=50`                  |
| Search conversations         | GET    | `/conversations/search/{url-encoded query}`                       |
| Get a conversation           | GET    | `/conversations/{conversation_id}`                                |
| Update a conversation        | PATCH  | `/conversations/{conversation_id}` with `{ status, assignee_id, tag_ids, ... }` |
| Conversation messages        | GET    | `/conversations/{conversation_id}/messages`                       |
| Reply to a conversation      | POST   | `/conversations/{conversation_id}/messages` with `{ body, author_id? }` |
| Conversation comments        | GET    | `/conversations/{conversation_id}/comments`                       |
| Add a comment                | POST   | `/conversations/{conversation_id}/comments` with `{ body }`       |
| Send a new message           | POST   | `/channels/{channel_id}/messages` with `{ to, subject?, body }`   |
| Inboxes / channels           | GET    | `/inboxes`, `/channels`                                           |
| Teammates                    | GET    | `/teammates`                                                      |
| Tags                         | GET    | `/tags`                                                           |
| Contacts / accounts          | GET    | `/contacts`, `/accounts`                                          |

## Tips

- **Lists are wrapped.** Results are in `_results`; the next page is in `_pagination.next`. That link is a full URL, possibly on the company's own host (`<company>.api.frontapp.com`): pass only its path and query (`new URL(next).pathname + new URL(next).search`) back through the proxy. `limit` is at most 100.
- **IDs carry a type prefix**: `cnv_` conversation, `msg_` message, `com_` comment, `inb_` inbox, `cha_` channel, `tea_` teammate, `tag_` tag, `crd_` contact.
- **Timestamps are Unix seconds** (floats), not ISO strings.
- **Search syntax** (`is:open`, `is:unassigned`, `tag:<name>`, `from:<email>`, `after:<unix>`) goes URL-encoded into the path, not in a query param.
- **Replies and new messages send real email/SMS** to customers. Confirm with the user before calling them, and prefer a comment for internal notes.
- **Private inboxes** need the private-resources namespace on the app *and* each teammate allowing API access in their own Front settings.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.
- **Rate limits** are per company and depend on the Front plan. A `429` carries `Retry-After`; back off instead of retrying in a loop, and prefer search over list-then-fetch loops.

**Docs**: [Front Core API Reference](https://dev.frontapp.com/reference/introduction)
