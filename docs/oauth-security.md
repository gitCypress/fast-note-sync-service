<!-- FORK-OWNED(DS-002): OAuth authorization boundaries and JWKS security notes. -->
# OAuth authorization boundaries

MCP and REST are separate OAuth resources. When REST OAuth is enabled, the effective MCP audience (the first `oauth.audience` entry, or `oauth.resource` if unset) must not equal `oauth.rest.resource`. The issuer must issue tokens for the intended resource only; changing service configuration does not revoke already issued tokens.

The first present claim among `scope`, `scp`, and `permissions` supplies delegated scopes, even if it is empty or malformed. Claims are never combined. Issuers that place role permissions in `permissions` should include an authoritative `scope` or `scp` claim on access tokens.

MCP permissions are limited by both the token's scopes and `default-fns-scope`, when configured. The FNS permission model treats write as including read, so MCP tokens must include both the corresponding read and write scopes to use write operations. Issuers previously relying on a fixed FNS scope with no delegated scopes must issue appropriate scopes. Static FNS tokens retain their existing behavior.

`fixed_uid` and `email_or_fixed_uid` can map multiple identities to one account and are only appropriate for an intentionally single-user issuer. Prefer email mapping with verified, stable identities for multi-user deployments. Repository failures no longer trigger the fixed UID fallback. Existing cached authenticated attachments may require a separate cache purge.

JWKS keys are cached for up to five minutes. Unknown key IDs can trigger at most one refresh per verifier every 30 seconds; publish new keys before signing with them and allow for this delay. Cached keys stop being trusted at expiry if refresh fails. For emergency key revocation, remove the compromised key at the issuer and restart every resource-server instance to immediately clear its in-memory cache. JWKS responses are limited to 1 MiB and 100 keys and redirects are rejected.
