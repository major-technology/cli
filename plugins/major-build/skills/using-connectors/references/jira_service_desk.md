# Major Platform Resource: Jira Service Management

Jira Service Management (subtype `jira_service_desk`) is a proxy-only resource — every call goes through Major's HTTP proxy. There is **no typed MCP tool and no generated TypeScript client**. The proxy resolves the connected Atlassian Cloud site (`https://<site>.atlassian.net`) at request time, so always pass a **leading-slash relative path** like `/rest/servicedeskapi/request`.

Only two path prefixes are allowed:

- `/rest/servicedeskapi/*` — the Service Management API (service desks, request types, customer requests, comments, transitions, queues)
- `/rest/api/3/*` — the Jira platform API that requests share (JQL search, issues, users, fields)

**Security**: Never set the `Authorization` header — the proxy injects it. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Jira Service Management-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

## HTTP Proxy via `createProxyFetch`

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.JIRA_SERVICE_DESK_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// List service desks, then a desk's request types
const desks = await (await proxyFetch("/rest/servicedeskapi/servicedesk")).json();
const types = await (await proxyFetch(`/rest/servicedeskapi/servicedesk/${desks.values[0].id}/requesttype`)).json();

// Create a customer request
const res = await proxyFetch("/rest/servicedeskapi/request", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    serviceDeskId: "1",
    requestTypeId: "10",
    requestFieldValues: { summary: "Laptop won't boot", description: "Black screen since this morning." },
  }),
});
if (!res.ok) throw new Error(`Jira Service Management ${res.status}: ${await res.text()}`);
const request = await res.json(); // request.issueKey, e.g. "IT-42"

// Add a public comment
await proxyFetch(`/rest/servicedeskapi/request/${request.issueKey}/comment`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ body: "We're looking into it.", public: true }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set. `JIRA_SERVICE_DESK_RESOURCE_ID` is the UUID of the connected resource.
- **Always pass a leading-slash path.** Paths outside `/rest/servicedeskapi/` and `/rest/api/3/` are rejected.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common endpoints

| What                         | Method | Path                                                                        |
| ---------------------------- | ------ | --------------------------------------------------------------------------- |
| List service desks           | GET    | `/rest/servicedeskapi/servicedesk`                                          |
| Request types for a desk     | GET    | `/rest/servicedeskapi/servicedesk/{serviceDeskId}/requesttype`              |
| Fields for a request type    | GET    | `/rest/servicedeskapi/servicedesk/{serviceDeskId}/requesttype/{id}/field`   |
| List my requests             | GET    | `/rest/servicedeskapi/request`                                              |
| Get one request              | GET    | `/rest/servicedeskapi/request/{issueIdOrKey}`                               |
| Create a request             | POST   | `/rest/servicedeskapi/request`                                              |
| Comments on a request        | GET    | `/rest/servicedeskapi/request/{issueIdOrKey}/comment`                       |
| Add a comment                | POST   | `/rest/servicedeskapi/request/{issueIdOrKey}/comment` with `{ body, public }` |
| Available transitions        | GET    | `/rest/servicedeskapi/request/{issueIdOrKey}/transition`                    |
| Perform a transition         | POST   | `/rest/servicedeskapi/request/{issueIdOrKey}/transition` with `{ id }`      |
| Queues for a desk            | GET    | `/rest/servicedeskapi/servicedesk/{serviceDeskId}/queue`                    |
| Issues in a queue            | GET    | `/rest/servicedeskapi/servicedesk/{serviceDeskId}/queue/{queueId}/issue`    |
| JQL search                   | GET    | `/rest/api/3/search/jql?jql=project%20%3D%20IT&fields=summary,status`       |

## Tips

- **Find ids before writing.** Creating a request needs a `serviceDeskId` and `requestTypeId`; read the request type's `field` list to learn which `requestFieldValues` are required.
- **`/rest/servicedeskapi/request` lists requests the connected account can see as a customer or agent.** For agent-style filtering (status, assignee, project), use JQL on `/rest/api/3/search/jql`.
- **Pagination** on `servicedeskapi` endpoints uses `start` + `limit` and returns `isLastPage`.
- **`public: false`** on a comment makes it internal (agents only).
- **Non-2xx upstream statuses are passed through** — always check `res.ok` / `res.status`.

**Docs**: [Jira Service Management Cloud REST API](https://developer.atlassian.com/cloud/jira/service-desk/rest/intro/)
