# Single sign-on (signed JWT gate)

Vidi ships with an **optional, off-by-default** authentication gate for people
who already run single sign-on in front of their self-hosted apps. When enabled,
Vidi refuses every request that doesn't carry a valid HS256-signed JWT. The author
runs it with [Pocket ID](https://pocket-id.org) as the identity provider.

> This gate is optional. If you only need to keep Vidi private, any protection
> you put in front of it works without it; see the main README.

## Settings

| Variable | Default | Description |
|----------|---------|-------------|
| `SSO_ENABLED` | `0` | Set exactly `1` to require signed JWTs on the entire app. Any other non-empty value except `0` fails startup. |
| `SSO_JWT_SECRET` | — | Shared HS256 signing secret, at least 32 characters. Use a high-entropy random value. Required when enabled. |
| `SSO_ISSUER` | — | Exact expected `iss` claim. Required when enabled. |
| `SSO_AUDIENCE` | — | Exact expected `aud` value (or a member of an audience array). Required when enabled. |
| `SSO_PUBLIC_URL` | — | Your canonical HTTPS origin, such as `https://vidi.example.com`, with no path, query or fragment. It's the only `Origin` allowed on mutations. Required when enabled. |
| `SSO_REDIRECT_HOST` | — | Optional old hostname, such as `old-vidi.example.com`, to redirect to `SSO_PUBLIC_URL` (see [Redirecting an old hostname](#redirecting-an-old-hostname)). |
| `VIDI_SSO_CONFIG` | `$HOME/.config/vidi/sso.json` | Optional protected JSON file the settings above can be read from (see below). |

## What the gate enforces

With `SSO_ENABLED=1`, **every request** (SPA, deep links, API, posters, assets,
favicon and `OPTIONS`) must supply exactly one of:

- `X-Vidi-Jwt: <JWT>` from the trusted authentication proxy, or
- `Authorization: Bearer <JWT>` from a machine client.

Multiple or conflicting credentials are rejected. There is no localhost bypass, no
trust in unsigned identity headers, no app login cookie, and no public share or
webhook exception. Missing or invalid credentials get a JSON **401**. No CORS
headers are sent, and responses carry `Cache-Control: private, no-store`.
`VIDI_ALLOWED_HOSTS` applies only while sign-in is off.

Token verification uses [`golang-jwt/jwt/v5`](https://golang-jwt.github.io/jwt/usage/parse/)
with **HS256 only** and the configured secret. A token needs a valid signature, a
future `exp`, an exact `iss` and `aud`, and a non-blank `sub`. `nbf` is checked when
it's present. Keys are never looked up from token-controlled `kid`, `jku` or JWKS
headers, and other algorithms are rejected. An invalid SSO configuration stops
startup before the database is opened.

For unsafe methods (POST/PUT/PATCH/DELETE), an `Origin` header that is present
must exactly match `SSO_PUBLIC_URL`. Offsite, `null`, empty or duplicate origins
get **403**. A valid JWT with no `Origin` at all is allowed, for machine clients.

## Protected config file

Before validating SSO or opening the database, Vidi reads a JSON object from
`VIDI_SSO_CONFIG` if that variable is set, otherwise from the default path in the
table above. This lets a service manager (systemd, launchd) keep its environment
unchanged while the secret lives in a locked-down file.

```json
{
  "SSO_ENABLED": "1",
  "SSO_ISSUER": "https://auth.example.com",
  "SSO_AUDIENCE": "vidi",
  "SSO_JWT_SECRET": "<at least 32 random characters>",
  "SSO_PUBLIC_URL": "https://vidi.example.com",
  "HOST": "127.0.0.1"
}
```

Rules:

- A missing **default** file is fine, and leaves SSO off. An explicitly set path
  that is missing or empty is an error, so set `VIDI_SSO_CONFIG` in production:
  then a moved or deleted file stops startup instead of opening the library.
- The file must be a regular file (no symlinks), owned by the user running Vidi,
  with mode **0600** or **0400**.
- Only the keys shown above plus `SSO_REDIRECT_HOST` are accepted, and every value must be a JSON **string**
  (`"1"`, not `1`). Unknown or duplicate keys, nulls, NUL characters, multiple
  JSON documents and files over 64 KiB are rejected.
- Real environment variables always win, **including deliberately empty ones**.
  The file only fills in variables that are absent.
- The file is read once at startup and isn't hot-reloaded.

```bash
install -d -m 700 ~/.config/vidi
install -m 600 /dev/null ~/.config/vidi/sso.json
$EDITOR ~/.config/vidi/sso.json
```

## Before enabling

1. **Put a forward-auth proxy in front of Vidi.** It must send its signed
   assertion in the `X-Vidi-Jwt` header. Vidi only validates assertions;
   it doesn't do OAuth redirects. Login and callback endpoints must be handled by
   your auth infrastructure, not forwarded to Vidi.
2. **Make the provider emit HS256 assertions** with the shared secret and your
   `iss`, `aud`, `sub` and a short-lived `exp`. Inspect a real assertion before
   enabling: an RS256/JWKS setup is not compatible.
3. **Strip client-supplied identity headers** at the public proxy and forward
   only one credential source. Keep port 8794 private, and never put the JWT
   secret in frontend code or URLs. All signed-in users share the same library;
   there's no per-user data.
4. **Preserve the real `Host` header** at the proxy.
5. **Supply the settings** through the environment or the protected file.

### Redirecting an old hostname

If Vidi used to live at another domain, set `SSO_REDIRECT_HOST` to that bare
hostname. When SSO is enabled, requests whose `Host` is exactly that name get a
**308** redirect to `SSO_PUBLIC_URL` for GET/HEAD, and **421** for other methods.
Without the setting, no host is redirected.

## Consequences

- **CLI and scripts:** unauthenticated `curl` or scripts stop working, even on
  localhost. They must send a valid, unexpired `Authorization: Bearer` JWT.
- **Expired sessions in the browser:** the frontend detects 401s, redirects and
  login HTML on API calls. It then does one full navigation to the current page,
  so the proxy can re-authenticate and land you back on the same deep link.
- **Docker:** keep `HOST=0.0.0.0` inside the container, the image default, and
  publish only `127.0.0.1:8794:8794` on the host behind your proxy.

## Device tokens (Apple TV)

Devices that can't use the sign-in page, such as the Apple TV app in `apple/tvOS/`,
send `Authorization: Bearer <token>` with a **device token** that Vidi issues
itself.

**Create and revoke them in Vidi:** open **Settings → Apple TV and other
devices**, name the device and choose **Create token**. The token is shown once.
It is signed with the same `SSO_JWT_SECRET`, `SSO_ISSUER` and `SSO_AUDIENCE` as
the proxy's assertions, has the subject `device:<id>`, a token ID (`jti`) and a
one-year expiry. Vidi records each token ID in the `machine_tokens` table, so
**Revoke** rejects that token at once without rotating the secret. A token Vidi
has no record of is refused, so restoring a backup older than a token, or
starting from an empty database, stops that token working: create a new one.

**Who can manage tokens:** only a person signed in through the proxy. A request
counts as that when its credential arrived in the proxy header, it is for the
canonical `SSO_PUBLIC_URL` host, and the token is not a device token. A device
token can never create or revoke tokens, so a stolen one cannot extend itself.
Revocation lookups fail closed. The API is `GET/POST /api/machine-tokens` and
`DELETE /api/machine-tokens/{id}`.

**Give devices a route that skips the sign-in page.** The proxy redirects any
request without a browser session, so devices need an address that reaches Vidi
directly, for example a second hostname: `https://vidi-tv.example.com` routed
straight to the loopback Vidi, while `https://vidi.example.com` stays behind the
sign-in proxy. Such a route is safe only while `SSO_ENABLED=1`, because Vidi's own gate
then checks every request (signature, `exp`, exact `iss`/`aud`, non-empty `sub`,
and revocation). Never put the signing secret in a client or a repository.

Tokens made by hand before this feature (without a recorded `jti`) keep working
until they expire, but they cannot be revoked individually. Replace them with
tokens from Settings; to cut them off early, rotate `SSO_JWT_SECRET` (and the
proxy's signing secret with it).

## Testing

```bash
go test ./...
node --test frontend/src/lib/session.test.js
```

The SSO tests use `httptest` handlers and synthetic claims, so they need no live
app, database or network.

References: [golang-jwt parsing](https://golang-jwt.github.io/jwt/usage/parse/) ·
[Pocket ID](https://pocket-id.org)
