# Major Platform Resource: ERPNext

ERPNext is a proxy-only resource — every call goes through Major's HTTP proxy to the customer's own ERPNext (Frappe) site. There is **no typed `erpnext_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/api/resource/Customer`; the proxy joins it to the site URL configured on the resource (each environment can point at a different site). Only paths under `/api` are allowed.

The connection is an API key and secret generated for one ERPNext user. Every call acts as that user: what you can read and write is what that user's roles allow.

**Security**: Never set the `Authorization` header — the proxy injects `token <api_key>:<api_secret>`. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no ERPNext-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

**Writes change the customer's books.** Confirm with the user before creating, updating, submitting, cancelling or deleting documents, and never write in a loop without the user asking for it. A submitted document (invoice, payment, stock entry) posts to the ledger and can only be cancelled, not edited.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper. Pass **leading-slash paths** instead of a full URL.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.ERPNEXT_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// List documents: fields, filters and order_by are JSON / URL-encoded query params
const params = new URLSearchParams({
  fields: JSON.stringify(["name", "customer", "grand_total", "status"]),
  filters: JSON.stringify([["status", "=", "Unpaid"]]),
  order_by: "posting_date desc",
  limit_start: "0",
  limit_page_length: "50",
});
const res = await proxyFetch(`/api/resource/${encodeURIComponent("Sales Invoice")}?${params}`, {
  headers: { Accept: "application/json" },
});
if (!res.ok) throw new Error(`ERPNext ${res.status}: ${await res.text()}`);
const { data } = await res.json(); // [{ name, customer, grand_total, status }, ...]

// Create a document
await proxyFetch("/api/resource/Customer", {
  method: "POST",
  headers: { "Content-Type": "application/json", Accept: "application/json" },
  body: JSON.stringify({ customer_name: "Acme Corp", customer_type: "Company" }),
});

// Partial update: send only the fields that change
await proxyFetch(`/api/resource/Customer/${encodeURIComponent("Acme Corp")}`, {
  method: "PUT",
  headers: { "Content-Type": "application/json", Accept: "application/json" },
  body: JSON.stringify({ customer_group: "Commercial" }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `ERPNEXT_RESOURCE_ID` is the UUID of the connected ERPNext resource.
- **Always pass a leading-slash path starting with `/api`.** The proxy only allows the configured site's host.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects it.

## Common ERPNext endpoints

DocType names have spaces (`Sales Invoice`, `Purchase Order`) — URL-encode them, and the document name too.

| What                       | Method | Path                                                                  |
| -------------------------- | ------ | --------------------------------------------------------------------- |
| Who am I                   | GET    | `/api/method/frappe.auth.get_logged_user`                             |
| List documents             | GET    | `/api/resource/{DocType}?fields=[…]&filters=[…]&limit_page_length=50` |
| Get one document           | GET    | `/api/resource/{DocType}/{name}`                                      |
| Create                     | POST   | `/api/resource/{DocType}` with the document fields                    |
| Update (partial)           | PUT    | `/api/resource/{DocType}/{name}` with only the changed fields         |
| Delete                     | DELETE | `/api/resource/{DocType}/{name}`                                      |
| Count                      | GET    | `/api/method/frappe.client.get_count?doctype={DocType}&filters=[…]`   |
| Call a whitelisted method  | GET / POST | `/api/method/{dotted.path}` (GET reads, POST changes data)        |
| Upload a file              | POST   | `/api/method/upload_file` (multipart)                                 |

Common DocTypes: `Customer`, `Supplier`, `Item`, `Sales Order`, `Sales Invoice`, `Purchase Order`, `Purchase Invoice`, `Payment Entry`, `Journal Entry`, `Stock Entry`, `Bin` (stock levels), `Account`, `Employee`.

## Tips

- **Responses are wrapped**: `/api/resource` returns `{ "data": … }`; `/api/method` returns `{ "message": … }`; `DELETE` returns `{ "message": "ok" }`.
- **Lists default to 20 rows and only `name`.** Always pass `fields`, and page with `limit_start` + `limit_page_length` (`limit` is an alias). Use `["*"]` for all fields only when you need them.
- **Filters** are a JSON array of `[field, operator, value]`, ANDed together (`=`, `!=`, `>`, `<`, `>=`, `<=`, `like`, `in`, `not in`, `between`, `is` with `"set"`/`"not set"`). `or_filters` takes the same shape and ORs them.
- **Child tables** (invoice `items`, `taxes`) come back on a single-document GET, not in list results. Send them as arrays of row objects when creating.
- **Field names vary between sites**: custom fields start with `custom_`, and sites differ by version. Read one document first (or `GET /api/resource/DocType/{DocType}` for the schema) rather than guessing field names.
- **Submittable documents** (invoices, orders, payments, stock entries) have `docstatus`: 0 draft, 1 submitted, 2 cancelled. Create as a draft, then submit with `PUT /api/resource/{DocType}/{name}` and `{ "docstatus": 1 }`; cancel with `POST /api/method/frappe.client.cancel` and `{ doctype, name }`. Submitted documents can't be edited.
- **Errors**: the body carries `exc_type` (e.g. `ValidationError`, `PermissionError`, `DoesNotExistError`, `DuplicateEntryError`) and often `_server_messages`, a JSON-encoded list of the messages ERPNext showed the user — read them, they say what's wrong. `401`/`403` usually means the key's user lacks the role, `404` a missing document, `417` a validation failure.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.

**Docs**: [Frappe REST API](https://docs.frappe.io/framework/user/en/api/rest)
