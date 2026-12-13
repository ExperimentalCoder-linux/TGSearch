# Authentication design

## Current implementation status

Authentication is not implemented in Stage 1. No API keys are requested, stored, transmitted, or logged by the current application.

## Intended components

- **Auth manager:** provider-neutral interface for storing, retrieving, validating, and deleting credentials.
- **Secret Service backend:** Linux desktop secret storage, accessed through the Secret Service API.
- **Provider adapters:** attach credentials to requests using each provider's documented authentication scheme.
- **Configuration:** stores non-secret preferences only, such as selected providers and model identifiers.

## Intended request flow

1. The user runs the provider login command or opens provider settings.
2. The application securely collects the provider API key.
3. The auth manager validates it with the provider when a validation endpoint is available.
4. The key is stored in the user's Secret Service collection under an application/provider-specific label.
5. During a request, the provider adapter asks the auth manager for the key and adds it to the HTTPS request.
6. Logout deletes the local stored credential. This does not necessarily revoke the key at the provider.

## Security requirements

- Never commit credentials or include them in example configuration files.
- Never store API keys in SQLite or ordinary application settings.
- Never print keys in terminal output, logs, errors, or debug traces.
- Use HTTPS and provider-specific documented authentication headers.
- Avoid logging request headers and redact sensitive error details.
- Keep provider credentials separate.
- Clearly distinguish local credential deletion from provider-side key revocation.

## References

- [Secret Service API specification](https://specifications.freedesktop.org/secret-service/latest/)
- [Go keyring library](https://github.com/zalando/go-keyring)
- [Brave Search API documentation](https://api.search.brave.com/app/documentation)
- [Gemini API key documentation](https://ai.google.dev/gemini-api/docs/api-key)
