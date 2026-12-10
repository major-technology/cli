# Major Platform Resource: Asana

Asana is a proxy-only resource — every call goes through Major's HTTP proxy to Asana's REST API (`https://app.asana.com/api/1.0`). There is **no typed `asana_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/tasks/{task_gid}`; the proxy joins it to `https://app.asana.com/api/1.0`.

The connection is a personal access token or a service account token that an admin pasted into Major. It acts with the full access of its user: what you can see and change is what that user (or service account) can in Asana. A `403` or a missing project means that user lacks access: tell the user to share the project with them in Asana. A `401` means the token was revoked: an admin must paste a new one on the connector in Major.

**Security**: Never set the `Authorization` header — the proxy injects it. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Asana-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

Pass `body` as a JSON **object** (`{ "data": { "name": "..." } }`), never as a JSON-encoded string.

See [using-http-proxy](http-proxy.md) for the full proxy reference.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper. Pass **leading-slash paths** instead of a full URL.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.ASANA_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Incomplete tasks in a project, with only the fields you need
const res = await proxyFetch(
  `/projects/${projectGid}/tasks?completed_since=now&limit=100&opt_fields=name,assignee.name,due_on,completed`,
);
if (!res.ok) throw new Error(`Asana ${res.status}: ${await res.text()}`);
const { data: tasks, next_page } = await res.json();

// Create a subtask (every write body is wrapped in "data")
await proxyFetch(`/tasks/${parentGid}/subtasks`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ data: { name: "Review contract", due_on: "2026-12-31" } }),
});

// Complete a task
await proxyFetch(`/tasks/${taskGid}`, {
  method: "PUT",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ data: { completed: true } }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `ASANA_RESOURCE_ID` is the UUID of the connected Asana resource.
- **Always pass a leading-slash path.** The proxy only allows `https://app.asana.com/api/1.0/...`.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common Asana endpoints

| What                          | Method | Path                                                                  |
| ----------------------------- | ------ | --------------------------------------------------------------------- |
| Connected user                | GET    | `/users/me`                                                           |
| Workspaces                    | GET    | `/workspaces`                                                         |
| Projects in a workspace       | GET    | `/projects?workspace={workspace_gid}`                                 |
| Tasks in a project            | GET    | `/projects/{project_gid}/tasks?completed_since=now`                   |
| Sections in a project         | GET    | `/projects/{project_gid}/sections`                                    |
| Get a task                    | GET    | `/tasks/{task_gid}`                                                   |
| Create a task                 | POST   | `/tasks` with `{ data: { name, workspace or projects, ... } }`        |
| Update a task                 | PUT    | `/tasks/{task_gid}` with `{ data: { ... } }`                          |
| Subtasks                      | GET    | `/tasks/{task_gid}/subtasks`                                          |
| Create a subtask              | POST   | `/tasks/{task_gid}/subtasks` with `{ data: { name, ... } }`           |
| Move under another parent     | POST   | `/tasks/{task_gid}/setParent` with `{ data: { parent } }`             |
| Add to a project / section    | POST   | `/tasks/{task_gid}/addProject`, `/sections/{section_gid}/addTask`     |
| Comments                      | GET    | `/tasks/{task_gid}/stories`                                           |
| Add a comment                 | POST   | `/tasks/{task_gid}/stories` with `{ data: { text } }`                 |
| Search tasks (premium)        | GET    | `/workspaces/{workspace_gid}/tasks/search?text=...`                   |
| Find by name                  | GET    | `/workspaces/{workspace_gid}/typeahead?resource_type=task&query=...`  |
| Custom fields on a project    | GET    | `/projects/{project_gid}/custom_field_settings`                       |

## Tips

- **Responses are wrapped** in `data`; write bodies must be too (`{ "data": { ... } }`).
- **Ask for fields with `opt_fields`.** Lists return only `gid`, `name` and `resource_type` by default; `opt_fields=name,assignee.name,due_on` adds more (including nested ones) without a call per item.
- **Pagination**: pass `limit` (at most 100); when `next_page` is non-null, repeat the call with `offset={next_page.offset}`.
- **IDs are strings** (`gid`), not numbers.
- **`completed_since=now`** returns only incomplete tasks; omit it to include completed ones.
- **Avoid one call per task.** Fetch with `opt_fields` (for example `subtasks.name`, `parent.name`) or use search instead of walking subtasks task by task.
- **Custom fields** are set by gid: `custom_fields: { "<field_gid>": "<enum_option_gid>" | "text" | number }`; read the gids from `/projects/{project_gid}/custom_field_settings`.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status`; error details are in `errors[].message`.
- **Rate limits** depend on the Asana plan. A `429` carries `Retry-After`; back off instead of retrying in a loop.

**Docs**: [Asana API Reference](https://developers.asana.com/reference/rest-api-reference)
