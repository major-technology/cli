# Major Platform Resource: Twilio

Twilio is a proxy-only resource — every call goes through Major's HTTP proxy. There is **no typed `twilio_*` MCP tool and no generated TypeScript client**.

- **Core API (messages, calls, phone numbers)**: pass a **leading-slash path** like `/Messages.json`. The proxy joins it to the connected account's root, `https://api.twilio.com/2010-04-01/Accounts/{AccountSid}`, so you never need the Account SID.
- **Product APIs (Verify, Lookup, Messaging Services, Conversations)**: pass the **full URL**, for example `https://verify.twilio.com/v2/Services/{ServiceSid}/Verifications`. The proxy allows `https://*.twilio.com`.

The connection is the customer's Account SID and Auth Token, so it can do anything that account can, **including spending its balance**.

**Security**: Never set the `Authorization` header — the proxy sends HTTP Basic auth with the Account SID and Auth Token. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## MCP Tools

Use the generic HTTP proxy tools — there are no Twilio-specific MCP tools.

- `mcp__resources__http_proxy_get` — Read-only GET. Args: `resourceId`, `url` (leading-slash path or full `*.twilio.com` URL), `headers?`, `timeoutMs?`
- `mcp__resources__http_proxy_invoke` — Any HTTP method. Args: `resourceId`, `method`, `url`, `headers?`, `body?`, `timeoutMs?`

Twilio takes **form-encoded bodies, not JSON**. With `http_proxy_invoke`, send `body: { type: "form", value: { To: "+15551234567", From: "+15557654321", Body: "Hello" } }`.

See [using-http-proxy](http-proxy.md) for the full proxy reference.

**Sending costs money and reaches real people.** Before sending an SMS, placing a call or starting a verification, confirm the recipient and the text with the user. Never send to a list in a loop without the user asking for it.

## HTTP Proxy via `createProxyFetch`

For app code, use the generic `createProxyFetch` as a `fetch` wrapper.

```typescript
import { createProxyFetch } from "@major-tech/resource-client";
import { tryGetContext } from "hono/context-storage";

const proxyFetch = createProxyFetch({
  baseUrl: process.env.MAJOR_API_BASE_URL!,
  resourceId: process.env.TWILIO_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

// Send an SMS (form-encoded)
const sendRes = await proxyFetch("/Messages.json", {
  method: "POST",
  headers: { "Content-Type": "application/x-www-form-urlencoded" },
  body: new URLSearchParams({ To: "+15551234567", From: "+15557654321", Body: "Your order has shipped." }),
});
if (!sendRes.ok) throw new Error(`Twilio ${sendRes.status}: ${await sendRes.text()}`);
const message = await sendRes.json(); // { sid, status: "queued", ... }

// Check delivery later
const statusRes = await proxyFetch(`/Messages/${message.sid}.json`);
const { status, error_code } = await statusRes.json(); // queued → sent → delivered | undelivered | failed

// Recent messages to a number (URLSearchParams encodes the "+")
const listRes = await proxyFetch(`/Messages.json?${new URLSearchParams({ To: "+15551234567", PageSize: "50" })}`);
const { messages, next_page_uri } = await listRes.json();

// Product API: look up a number's line type (full URL)
const lookupRes = await proxyFetch(
  `https://lookups.twilio.com/v2/PhoneNumbers/${encodeURIComponent("+15551234567")}?Fields=line_type_intelligence`,
);
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `TWILIO_RESOURCE_ID` is the UUID of the connected Twilio resource.
- **Leading-slash paths are relative to the account root.** Write `/Messages.json`, not `/2010-04-01/Accounts/AC…/Messages.json`.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects it.

## Common Twilio endpoints

| What                        | Method | Path or URL                                                                                     |
| --------------------------- | ------ | ----------------------------------------------------------------------------------------------- |
| Send SMS / MMS / WhatsApp   | POST   | `/Messages.json` with `To`, `From` (or `MessagingServiceSid`), `Body`, `MediaUrl?`              |
| Get a message               | GET    | `/Messages/{MessageSid}.json`                                                                   |
| List messages               | GET    | `/Messages.json?To=…&From=…&DateSent=YYYY-MM-DD&PageSize=…`                                     |
| Place a call                | POST   | `/Calls.json` with `To`, `From`, and `Url` or `Twiml`                                           |
| List calls                  | GET    | `/Calls.json?To=…&Status=completed&PageSize=…`                                                  |
| The account's phone numbers | GET    | `/IncomingPhoneNumbers.json`                                                                    |
| Look up a phone number      | GET    | `https://lookups.twilio.com/v2/PhoneNumbers/{E.164}?Fields=line_type_intelligence`              |
| Start a verification        | POST   | `https://verify.twilio.com/v2/Services/{ServiceSid}/Verifications` with `To`, `Channel`         |
| Check a verification code   | POST   | `https://verify.twilio.com/v2/Services/{ServiceSid}/VerificationCheck` with `To`, `Code`        |
| Messaging services          | GET    | `https://messaging.twilio.com/v1/Services`                                                      |

## Tips

- **Phone numbers are E.164** (`+15551234567`). In a query string or URL path the `+` must be encoded as `%2B`; `URLSearchParams` and `encodeURIComponent` do this.
- **`From` must be a number or sender the account owns.** Read `/IncomingPhoneNumbers.json` to find one; don't invent it. WhatsApp uses `whatsapp:+1…` for both `To` and `From`.
- **A `201` means queued, not delivered.** Delivery is asynchronous: read the message again later, or pass `StatusCallback` with a URL of the app.
- **Pagination**: list responses carry `next_page_uri`, a path starting at `/2010-04-01/...`. That is not relative to the account root, so follow it as `https://api.twilio.com` + `next_page_uri`. Product APIs return `meta.next_page_url`, already a full URL.
- **Errors are JSON** with `code`, `message` and `more_info`. Common ones: `21211` invalid `To` number, `21608` trial account sending to an unverified number, `21610` recipient opted out, `20003` bad credentials (reconnect), `20429` or HTTP `429` rate limited — wait, don't retry in a loop.
- **Test credentials** make calls that are validated but never sent or charged; they only work against Twilio's magic test numbers.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.

**Docs**: [Twilio API Reference](https://www.twilio.com/docs/usage/api)
