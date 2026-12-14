# Major Platform Resource: PandaDoc

PandaDoc (subtype `pandadoc`) is a proxy-only resource — every call goes through Major's HTTP proxy. There is **no typed MCP tool and no generated TypeScript client**. The proxy targets `https://api.pandadoc.com`, so always pass a **leading-slash relative path** like `/public/v1/documents`.

Only paths under `/public` (`/public/v1/*`, `/public/v2/*`) are allowed. The connected API key acts as the PandaDoc user who created it, so calls see that user's workspace.

**Security**: Never set the `Authorization` header — the proxy injects `API-Key <key>`. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no PandaDoc-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

## HTTP Proxy via `createProxyFetch`

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.PANDADOC_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Recently completed documents
const { results } = await (await proxyFetch("/public/v1/documents?status=2&count=20")).json();

// Create a document from a template, wait for it to leave "uploaded", then send it
const created = await proxyFetch("/public/v1/documents", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    name: "Acme — Order Form",
    template_uuid: "TEMPLATE_ID",
    recipients: [{ email: "buyer@example.com", first_name: "Sam", last_name: "Lee", role: "Client" }],
    tokens: [{ name: "Client.Company", value: "Acme" }],
  }),
});
if (!created.ok) throw new Error(`PandaDoc ${created.status}: ${await created.text()}`);
const doc = await created.json(); // doc.id, doc.status === "document.uploaded"

// Poll GET /public/v1/documents/{id} until status is "document.draft", then:
await proxyFetch(`/public/v1/documents/${doc.id}/send`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ message: "Please review and sign.", silent: false }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set. `PANDADOC_RESOURCE_ID` is the UUID of the connected resource.
- **Always pass a leading-slash path.** Paths outside `/public` are rejected.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common endpoints

| What                        | Method | Path                                                 |
| --------------------------- | ------ | ---------------------------------------------------- |
| List documents              | GET    | `/public/v1/documents?q=&status=&count=&page=`       |
| Document status             | GET    | `/public/v1/documents/{id}`                          |
| Document details (fields, recipients, tokens) | GET | `/public/v1/documents/{id}/details` |
| Create a document           | POST   | `/public/v1/documents`                               |
| Send a document             | POST   | `/public/v1/documents/{id}/send`                     |
| Download a PDF              | GET    | `/public/v1/documents/{id}/download`                 |
| List templates              | GET    | `/public/v1/templates?q=&count=&page=`               |
| Template details (roles, tokens, fields) | GET | `/public/v1/templates/{id}/details`     |
| List contacts               | GET    | `/public/v1/contacts`                                |

## Tips

- **Read the template before creating from it.** `/templates/{id}/details` lists the recipient `roles` and `tokens` the create body must fill.
- **Creation is asynchronous.** A new document starts as `document.uploaded`; sending before it reaches `document.draft` fails.
- **Status filter values are numeric** on the list endpoint (for example `0` draft, `1` sent, `2` completed); the document itself reports strings like `document.completed`.
- **Pagination** uses `count` + `page` (1-based).
- **Download returns the PDF bytes**, not JSON — read it with `res.arrayBuffer()`.
- **Non-2xx upstream statuses are passed through** — always check `res.ok` / `res.status`.

**Docs**: [PandaDoc API reference](https://developers.pandadoc.com/reference/about)
