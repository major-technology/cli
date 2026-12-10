# Major Platform Resource: Calendly

Calendly is a proxy-only resource — every call goes through Major's HTTP proxy to the Calendly API v2 (`https://api.calendly.com`). There is **no typed `calendly_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/users/me`; the proxy prefixes `https://api.calendly.com`. Absolute `https://api.calendly.com/...` URLs also work; any other host is refused.

**Security**: Never set the `Authorization` header — the proxy injects the connected account's OAuth token. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Calendly-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

## HTTP Proxy via `createProxyFetch`

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.CALENDLY_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Who is connected, and which organization they belong to
const meRes = await proxyFetch("/users/me");
if (!meRes.ok) throw new Error(`Calendly ${meRes.status}: ${await meRes.text()}`);
const { resource: me } = await meRes.json();
// me.uri = "https://api.calendly.com/users/<uuid>", me.current_organization = "https://api.calendly.com/organizations/<uuid>"

// Upcoming meetings for the connected user
const params = new URLSearchParams({
  user: me.uri,
  status: "active",
  min_start_time: new Date().toISOString(),
  sort: "start_time:asc",
  count: "50",
});
const events = await proxyFetch(`/scheduled_events?${params}`);
const { collection, pagination } = await events.json();

// Invitees of one event (the uuid is the last segment of the event's uri)
const eventUuid = collection[0].uri.split("/").pop();
const invitees = await proxyFetch(`/scheduled_events/${eventUuid}/invitees`);

// Cancel an event
await proxyFetch(`/scheduled_events/${eventUuid}/cancellation`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ reason: "Rescheduling" }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `CALENDLY_RESOURCE_ID` is the UUID of the connected Calendly resource.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common Calendly endpoints

| What                             | Method | Path                                                                                     |
| -------------------------------- | ------ | ---------------------------------------------------------------------------------------- |
| Connected user (+ org URI)       | GET    | `/users/me`                                                                              |
| Event types                      | GET    | `/event_types?user={userUri}` or `?organization={orgUri}`                                |
| Scheduled events                 | GET    | `/scheduled_events?user={userUri}&min_start_time=…&max_start_time=…&status=active`       |
| One scheduled event              | GET    | `/scheduled_events/{uuid}`                                                               |
| Invitees of an event             | GET    | `/scheduled_events/{uuid}/invitees`                                                      |
| Cancel an event                  | POST   | `/scheduled_events/{uuid}/cancellation` with body `{ "reason": "…" }`                    |
| Single-use scheduling link       | POST   | `/scheduling_links` with body `{ "max_event_count": 1, "owner": "{eventTypeUri}", "owner_type": "EventType" }` |
| Available times for an event type | GET   | `/event_type_available_times?event_type={eventTypeUri}&start_time=…&end_time=…`          |
| Busy times                       | GET    | `/user_busy_times?user={userUri}&start_time=…&end_time=…`                                |
| Organization members             | GET    | `/organization_memberships?organization={orgUri}`                                        |
| Routing forms                    | GET    | `/routing_forms?organization={orgUri}`                                                   |

## Tips

- **Start with `/users/me`.** Most list endpoints require a `user` or `organization` filter, given as the **full URI** (`https://api.calendly.com/users/<uuid>`), not a bare uuid. Read both from `/users/me` (`resource.uri`, `resource.current_organization`). Organization-wide filters need the connected user to be an org admin.
- **URIs vs uuids.** Responses reference everything by full URI; path parameters take the uuid, the last segment of that URI.
- **Responses are wrapped**: a single object is under `resource`, a list under `collection` with `pagination`.
- **Pagination**: pass `count` (max 100) and follow `pagination.next_page` (or its `page_token`) until it is null.
- **Times are ISO 8601 UTC.** Availability endpoints (`/event_type_available_times`, `/user_busy_times`) accept at most a 7-day window; split longer ranges.
- **Scopes**: a `403` titled `Insufficient scope` lists the missing scopes in `required_scopes`. The admin must enable them on their Calendly OAuth app and reconnect the connector.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.

**Docs**: [Calendly API v2 reference](https://developer.calendly.com/api-docs)
