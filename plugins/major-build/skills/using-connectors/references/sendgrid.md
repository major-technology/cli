# Major Platform Resource: SendGrid

SendGrid is a proxy-only resource — every call goes through Major's HTTP proxy to the Twilio SendGrid v3 API (`https://api.sendgrid.com/v3`). There is **no typed `sendgrid_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash path** like `/mail/send`; the proxy joins it to `https://api.sendgrid.com/v3`.

The connection is the customer's SendGrid API key. What you can do is what the key's scopes allow: a restricted key may only have Mail Send. `GET /scopes` lists what the key can do. EU-regional accounts (`api.eu.sendgrid.com`) are not supported.

**Security**: Never set the `Authorization` header — the proxy injects the key. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no SendGrid-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url` (leading-slash path), `headers?`, `body?`, `timeoutMs?`

See [using-http-proxy](http-proxy.md) for the full proxy reference.

**Sending email reaches real people.** Confirm recipients, sender and content with the user before calling `/mail/send`, and never send to a list in a loop without the user asking for it. To check a payload without sending, set `mail_settings.sandbox_mode.enable: true`: SendGrid validates the request body without delivering it.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper. Pass **leading-slash paths** instead of a full URL.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.SENDGRID_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Send a plain email
const res = await proxyFetch("/mail/send", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    personalizations: [{ to: [{ email: "jane@example.com", name: "Jane" }] }],
    from: { email: "noreply@example.com", name: "Acme" }, // must be a verified sender
    subject: "Your report is ready",
    content: [
      { type: "text/plain", value: "Hi Jane, your report is ready." },
      { type: "text/html", value: "<p>Hi Jane, your report is ready.</p>" },
    ],
  }),
});
// 202 Accepted on success
if (!res.ok) throw new Error(`SendGrid ${res.status}: ${await res.text()}`);

// Send with a dynamic template (template ids start with "d-")
await proxyFetch("/mail/send", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    personalizations: [
      { to: [{ email: "jane@example.com" }], dynamic_template_data: { firstName: "Jane", total: "$42.00" } },
    ],
    from: { email: "noreply@example.com" },
    template_id: "d-0123456789abcdef0123456789abcdef",
  }),
});
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `SENDGRID_RESOURCE_ID` is the UUID of the connected SendGrid resource.
- **Always pass a leading-slash path.** The proxy only allows `api.sendgrid.com`.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects it.

## Common SendGrid endpoints

| What                         | Method | Path                                                                          |
| ---------------------------- | ------ | ----------------------------------------------------------------------------- |
| Scopes of this key           | GET    | `/scopes`                                                                     |
| Send email                   | POST   | `/mail/send`                                                                  |
| List dynamic templates       | GET    | `/templates?generations=dynamic&page_size=50` (`page_size` required, max 200)                                 |
| Get a template               | GET    | `/templates/{template_id}`                                                    |
| Verified senders             | GET    | `/verified_senders`                                                           |
| Authenticated domains        | GET    | `/whitelabel/domains`                                                         |
| Add or update contacts       | PUT    | `/marketing/contacts` with `{ list_ids?, contacts: [{ email, first_name, … }] }` |
| Search contacts              | POST   | `/marketing/contacts/search` with `{ query }` (SGQL)                          |
| Marketing lists              | GET    | `/marketing/lists`                                                            |
| Global stats                 | GET    | `/stats?start_date=YYYY-MM-DD`                                                |
| Bounces / blocks / spam      | GET    | `/suppression/bounces`, `/suppression/blocks`, `/suppression/spam_reports`    |
| Global unsubscribes          | GET    | `/suppression/unsubscribes`                                                   |

## Tips

- **`from` must be a verified sender** (Single Sender Verification or an authenticated domain). Otherwise `/mail/send` returns `403`; check `/verified_senders` and `/whitelabel/domains` and tell the user.
- **One request, many recipients**: each `personalizations` entry is a separate message with its own `to`, `subject` and `dynamic_template_data`. Up to 1,000 recipients per request. Everyone in one entry's `to` sees each other — use one entry per recipient for individual emails.
- **Attachments** go inline as base64: `attachments: [{ content, filename, type, disposition: "attachment" }]`. The whole request must stay under 30 MB.
- **Scheduling**: `send_at` takes a Unix timestamp up to 72 hours ahead.
- **Contacts are asynchronous**: `PUT /marketing/contacts` returns `202` with a `job_id`; the contacts appear a few minutes later. Poll `GET /marketing/contacts/imports/{job_id}` if you need to know when.
- **Rate limits**: on a `429`, back off before retrying; don't retry in a loop.
- **Errors**: `400` has an `errors` array with `message` and `field` — read it, it says exactly what's wrong; `401` bad key (reconnect with a new key); `403` the key lacks the scope or the sender isn't verified; `413` payload too large.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.

**Docs**: [SendGrid API Reference](https://www.twilio.com/docs/sendgrid/api-reference)
