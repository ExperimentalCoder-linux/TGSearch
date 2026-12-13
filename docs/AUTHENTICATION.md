# Authentication design

## Current implementation status

Stage 2 implements Brave Search API authentication using the `BRAVE_API_KEY` process environment variable. TGSearch does not persist this value. Linux Secret Service integration is planned for Stage 3.

## Current Brave request flow

1. The user obtains a Brave Search API key from the Brave Search API dashboard.
2. The user enters the key at a hidden shell prompt and launches TGSearch with the variable set only for that process.
3. Application startup reads `BRAVE_API_KEY` from the environment.
4. The Brave provider validates that the key is present before making a request.
5. The provider sends an HTTPS GET request to `https://api.search.brave.com/res/v1/web/search`.
6. The key is sent in the `X-Subscription-Token` header, as required by Brave.
7. Brave returns JSON web results; TGSearch normalizes the title, URL, description, and domain for the UI.

## Components

- **Search provider interface:** provider-neutral `Search(ctx, query)` contract and normalized result type.
- **Brave client:** validates input, builds the request, attaches the token header, applies HTTP timeout, parses results, and maps HTTP failures to typed errors.
- **Application startup:** reads the environment variable and injects the provider into the UI.
- **UI:** reports missing credentials and common provider errors without inventing results.
- **GitHub Actions:** runs unit tests and static analysis without requiring a real API key.

## Current credential handling

- The key is read from the process environment.
- It is not stored in SQLite, config files, logs, request URLs, or source code.
- The client sends it only in the `X-Subscription-Token` HTTP header over HTTPS.
- Error handling does not print the API response body or authentication header.
- The recommended Fish setup uses hidden input and scopes the variable to the application process.

Environment variables are a temporary development mechanism, not the final credential vault. Other processes launched with the same environment may inherit the variable, and a privileged local process may be able to inspect process environments.

## Stage 3 target design

- **Auth manager:** provider-neutral interface for storing, retrieving, validating, and deleting credentials.
- **Secret Service backend:** Linux desktop secret storage, accessed through the Secret Service API.
- **Provider adapters:** attach credentials using each provider's documented authentication scheme.
- **Configuration:** stores non-secret preferences only, such as selected providers and model identifiers.

## Security requirements

- Never commit credentials or include them in example configuration files.
- Never store API keys in SQLite or ordinary application settings.
- Never print keys in terminal output, logs, errors, or debug traces.
- Use HTTPS and provider-specific documented authentication headers.
- Avoid logging request headers and redact sensitive error details.
- Keep provider credentials separate.
- Clearly distinguish local credential deletion from provider-side key revocation.

## References

- [Brave Search API authentication](https://api-dashboard.search.brave.com/documentation/guides/authentication)
- [Brave Search Web Search API](https://api-dashboard.search.brave.com/documentation/services/web-search)
- [Secret Service API specification](https://specifications.freedesktop.org/secret-service/latest/)
- [Go keyring library](https://github.com/zalando/go-keyring)
