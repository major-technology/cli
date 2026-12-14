# Major Platform Resource: DocuSign eSignature

DocuSign eSignature (subtype `docusign_esign`) is a proxy-only resource: every call goes through Major's HTTP proxy. There is **no typed MCP tool and no generated TypeScript client**. The user connects with OAuth through Major's DocuSign app; the proxy injects `Bearer <token>` and refreshes it.

The first connection in an environment pins it to one DocuSign account (the login's default account). The proxy's base URL is that account's eSignature REST root, `{base_uri}/restapi/v2.1/accounts/{accountId}`, so pass a **leading-slash path relative to the account**, like `/envelopes`. Never put `/restapi/...` or the account id in the path yourself. Only that account's paths are allowed, plus one absolute URL for identity: `GET https://account.docusign.com/oauth/userinfo` (`https://account-d.docusign.com/oauth/userinfo` on a demo account).

With per-user OAuth, each call acts as the DocuSign user who connected, inside the pinned account.

**Security**: Never set the `Authorization` header — the proxy injects it. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no DocuSign-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

## HTTP Proxy via `createProxyFetch`

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.DOCUSIGN_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Envelopes changed in the last 30 days (from_date is required)
const since = new Date(Date.now() - 30 * 864e5).toISOString();
const { envelopes } = await (
  await proxyFetch(`/envelopes?from_date=${encodeURIComponent(since)}&status=completed&count=20`)
).json();

// Send a template for signature
const res = await proxyFetch("/envelopes", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    templateId: "TEMPLATE_ID",
    emailSubject: "Acme — Order Form",
    templateRoles: [{ roleName: "Signer", name: "Sam Lee", email: "buyer@example.com" }],
    status: "sent", // "created" saves a draft instead
  }),
});
if (!res.ok) throw new Error(`DocuSign ${res.status}: ${await res.text()}`);
const { envelopeId } = await res.json();

// Signed PDF (all documents combined) once the envelope is completed
const pdf = await (await proxyFetch(`/envelopes/${envelopeId}/documents/combined`)).arrayBuffer();
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set. `DOCUSIGN_RESOURCE_ID` is the UUID of the connected resource.
- **Always pass a leading-slash path relative to the account** (`/envelopes`, not `/restapi/v2.1/accounts/.../envelopes`). Other accounts' paths are rejected.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common endpoints

| What                                   | Method | Path                                                         |
| -------------------------------------- | ------ | ------------------------------------------------------------ |
| Who is connected, which accounts       | GET    | `https://account.docusign.com/oauth/userinfo` (absolute URL) |
| List envelopes                         | GET    | `/envelopes?from_date=&status=&search_text=&count=&start_position=` |
| Envelope status                        | GET    | `/envelopes/{envelopeId}`                                    |
| Envelope recipients and their status   | GET    | `/envelopes/{envelopeId}/recipients`                         |
| Create (and send) an envelope          | POST   | `/envelopes`                                                 |
| Send a draft / void an envelope        | PUT    | `/envelopes/{envelopeId}` with `{"status":"sent"}` or `{"status":"voided","voidedReason":"..."}` |
| List an envelope's documents           | GET    | `/envelopes/{envelopeId}/documents`                          |
| Download the combined PDF              | GET    | `/envelopes/{envelopeId}/documents/combined`                 |
| Download one document                  | GET    | `/envelopes/{envelopeId}/documents/{documentId}`             |
| Form field values entered by signers   | GET    | `/envelopes/{envelopeId}/form_data`                          |
| List templates                         | GET    | `/templates?search_text=&count=&start_position=`             |
| Template details (roles, documents)    | GET    | `/templates/{templateId}`                                    |
| Embedded signing URL                   | POST   | `/envelopes/{envelopeId}/views/recipient`                    |

## Tips

- **Read the template before sending it.** `GET /templates/{templateId}` lists the recipient roles; each `templateRoles[].roleName` must match one exactly.
- **Listing envelopes needs a filter**: `from_date` (or `envelope_ids`/`folder_ids`), otherwise DocuSign returns 400.
- **Uploading your own document** instead of a template: put it in `documents[]` as `documentBase64` with `name`, `fileExtension` and `documentId`, and add signers under `recipients.signers[]` with `tabs` (for example `signHereTabs` with an `anchorString`).
- **Embedded signing** needs the signer created with a `clientUserId`; then POST `views/recipient` with the same `clientUserId`, `email`, `userName` and a `returnUrl`. The returned URL is single-use and expires in minutes.
- **Don't poll hard.** DocuSign allows 3,000 API calls per hour per account by default and asks that one envelope's status be checked no more than once every 15 minutes.
- **Pagination** uses `count` + `start_position` (0-based); responses carry `resultSetSize`, `totalSetSize` and `nextUri`.
- **Downloads return PDF bytes**, not JSON — read them with `res.arrayBuffer()`.
- **Non-2xx upstream statuses are passed through** — always check `res.ok` / `res.status`. A 401 means the user must reconnect.

**Docs**: [DocuSign eSignature REST API reference](https://developers.docusign.com/docs/esign-rest-api/reference/)
