# Major Platform Resource: WhatsApp Business

WhatsApp Business is a proxy-only resource — every call goes through Major's HTTP proxy to the WhatsApp Cloud API on Meta's Graph API (`https://graph.facebook.com`). There is **no typed `whatsapp_*` MCP tool and no generated TypeScript client**. Pass a **leading-slash, versioned path** like `/v21.0/{phone-number-id}/messages`; the proxy joins it to `https://graph.facebook.com`.

The connection is the customer's own Meta System User access token. What you can reach is the WhatsApp Business Accounts (WABAs) and phone numbers assigned to that System User in Meta Business Settings, with the `whatsapp_business_messaging` (send) and `whatsapp_business_management` (numbers, templates) permissions. An error with code `190` means the token is invalid or expired; code `10` or `200` means a missing permission or asset. Tell the user to fix the System User in Meta Business Settings and update the token on the connector in Major.

**Security**: Never set the `Authorization` header — the proxy injects it. Reserved headers (`Authorization`, `Cookie`, `Host`, `Forwarded`, `X-Forwarded-*`, `X-Real-Ip`, `X-Major-*`) are stripped on the way out.

---

## Find the phone number ID first

Every send goes to `/{version}/{phone-number-id}/messages`, and the connector does not store that ID. Ask the user for their **Phone Number ID** (and **WhatsApp Business Account ID** for templates). Both are shown in Meta's App Dashboard → WhatsApp → API Setup. With the WABA ID you can list its numbers yourself: `GET /v21.0/{waba-id}/phone_numbers`. The Phone Number ID is not the phone number itself.

## MCP Tools

Use the generic HTTP proxy tools — there are no WhatsApp-specific MCP tools.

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
  resourceId: process.env.WHATSAPP_RESOURCE_ID!,
  majorJwtToken: process.env.MAJOR_JWT_TOKEN!,
  getUserJwt: () => tryGetContext()?.req.header("x-major-user-jwt"),
});

const PHONE_NUMBER_ID = process.env.WHATSAPP_PHONE_NUMBER_ID!;

// Send an approved template (required to start a conversation)
const res = await proxyFetch(`/v21.0/${PHONE_NUMBER_ID}/messages`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    messaging_product: "whatsapp",
    to: "15551234567",
    type: "template",
    template: { name: "order_update", language: { code: "en_US" }, components: [{ type: "body", parameters: [{ type: "text", text: "#1042" }] }] },
  }),
});
if (!res.ok) throw new Error(`WhatsApp ${res.status}: ${await res.text()}`);
const { messages } = await res.json(); // messages[0].id is the wamid

// Free-form text (only inside the 24-hour customer service window)
await proxyFetch(`/v21.0/${PHONE_NUMBER_ID}/messages`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ messaging_product: "whatsapp", to: "15551234567", type: "text", text: { body: "Thanks, we're on it." } }),
});

// Download received media: resolve the media id, then fetch its URL through the same proxy
const media = await (await proxyFetch(`/v21.0/${mediaId}`)).json(); // { url, mime_type, ... }
const file = await proxyFetch(media.url); // lookaside.fbsbx.com is allowlisted; the proxy adds the token
```

**Rules:**

- `MAJOR_API_BASE_URL` and `MAJOR_JWT_TOKEN` are platform-managed env vars — assume they're set, don't ask the user to provide them. `WHATSAPP_RESOURCE_ID` is the UUID of the connected WhatsApp resource; the phone number ID is the user's to supply (store it as an app env var).
- **Always pass a leading-slash path with a Graph API version** (`/v21.0/...`). The only full URLs to pass are media URLs on `lookaside.fbsbx.com`; any other host is rejected.
- **`resourceId` must be a static string literal** — the query extractor only tracks proxy calls when the resource id is known at build time.
- Backend code only. `getUserJwt` forwards the signed-in user (in an older Next.js app, import from `@major-tech/resource-client/next`, which supplies it).
- Do NOT set the `Authorization` header — the proxy injects upstream auth.

## Common WhatsApp Cloud API endpoints

| What                         | Method | Path                                                                 |
| ---------------------------- | ------ | -------------------------------------------------------------------- |
| Token identity               | GET    | `/v21.0/me`                                                          |
| Phone numbers of a WABA      | GET    | `/v21.0/{waba-id}/phone_numbers`                                     |
| Phone number details         | GET    | `/v21.0/{phone-number-id}?fields=display_phone_number,verified_name,quality_rating` |
| Send a message               | POST   | `/v21.0/{phone-number-id}/messages` with `{ messaging_product: "whatsapp", to, type, ... }` |
| Mark a message read          | POST   | `/v21.0/{phone-number-id}/messages` with `{ messaging_product: "whatsapp", status: "read", message_id }` |
| List message templates       | GET    | `/v21.0/{waba-id}/message_templates?fields=name,status,language,components` |
| Create a message template    | POST   | `/v21.0/{waba-id}/message_templates` with `{ name, language, category, components }` |
| Upload media                 | POST   | `/v21.0/{phone-number-id}/media` (multipart: `file`, `type`, `messaging_product=whatsapp`) |
| Get media URL                | GET    | `/v21.0/{media-id}`                                                  |
| Business profile             | GET    | `/v21.0/{phone-number-id}/whatsapp_business_profile?fields=about,description,email,websites` |

## Tips

- **The API cannot read message history.** There is no endpoint to list received or sent messages; inbound messages and delivery statuses only arrive by Meta webhook. Don't promise the user an inbox view from this connector.
- **24-hour customer service window.** Free-form messages (`text`, `image`, ...) only go through within 24 hours of the recipient's last message. Outside it, send an **approved template**; otherwise the send fails with error `131047`.
- **`to` is a phone number in international format, digits only** (`15551234567`), not the Phone Number ID.
- **Sends are real.** Every message reaches a real person and Meta bills the business per conversation. Confirm recipients and content with the user before sending, and never loop sends without their OK.
- **Errors use Graph's shape**: `{ error: { message, type, code, error_subcode, fbtrace_id } }`. Read `code` (and `error_data.details`) rather than the HTTP status alone.
- **Templates need Meta's approval** before they can be sent; a new template starts `PENDING`.
- **Non-2xx upstream statuses are passed through** — always inspect `res.ok` / `res.status` before treating the body as success.
- **Rate limits** are per phone number (throughput) and per business (messaging tier). Back off on code `130429` / `131056` instead of retrying in a loop.

**Docs**: [WhatsApp Cloud API Reference](https://developers.facebook.com/docs/whatsapp/cloud-api/reference)
