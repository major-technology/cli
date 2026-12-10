# Major Platform Resource: Front

Front is proxy-only: no `front_*` MCP tools and no generated client. Call Front's Core API through the HTTP proxy with **leading-slash paths** (`/conversations`); the proxy joins them to `https://api2.frontapp.com` and injects auth. Never set `Authorization`.

- Agent: `mcp__resources__http_proxy_get` (reads) and `mcp__resources__http_proxy_invoke` (writes). See [http-proxy.md](http-proxy.md).
- App code: `createProxyFetch`, as in [http-proxy.md](http-proxy.md), with `resourceId` set to the Front resource's id as a static string.

```typescript
const res = await proxyFetch("/conversations?q[statuses][]=unassigned&limit=50");
if (!res.ok) throw new Error(`Front ${res.status}: ${await res.text()}`);
const { _results, _pagination } = await res.json();
```

## Common endpoints

| What                    | Method | Path                                                      |
| ----------------------- | ------ | --------------------------------------------------------- |
| Conversations           | GET    | `/conversations`                                          |
| Search conversations    | GET    | `/conversations/search/{url-encoded query}`               |
| Messages / comments     | GET    | `/conversations/{id}/messages`, `/conversations/{id}/comments` |
| Update a conversation   | PATCH  | `/conversations/{id}` with `{ status, assignee_id, ... }` |
| Add a comment           | POST   | `/conversations/{id}/comments` with `{ body }`            |
| Reply                   | POST   | `/conversations/{id}/messages` with `{ body }`            |
| Inboxes, teammates, tags, contacts | GET | `/inboxes`, `/teammates`, `/tags`, `/contacts`   |

## Tips

- **Pagination**: results are in `_results`. `_pagination.next` is a full URL, possibly on the company host (`<company>.api.frontapp.com`), which the proxy rejects: pass only its path and query back.
- **A reply sends a real message** to the customer. Confirm with the user first; use a comment for internal notes.
- **`403`** means the customer's Front app wasn't granted that permission. A Front admin adds it to the app and reconnects the connector in Major.
- Timestamps are Unix seconds; IDs carry a type prefix (`cnv_`, `msg_`, `inb_`, `tea_`, `tag_`).

**Docs**: [Front Core API Reference](https://dev.frontapp.com/reference/introduction)
