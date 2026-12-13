# Authentication design

## Current implementation status

Stage 2 authenticates to the Gemini API using the `GEMINI_API_KEY` process environment variable. TGSearch does not persist this value. Linux Secret Service integration is planned for Stage 3.

## How to obtain the key

1. Sign in to [Google AI Studio](https://aistudio.google.com/api-keys).
2. Select **Create API key**.
3. Select an existing project or create a project in AI Studio.
4. Copy the generated Gemini API key.

See Google's [Gemini API getting-started guide](https://ai.google.dev/gemini-api/docs/get-started).

## Current request flow

1. The user creates a Gemini API key in Google AI Studio.
2. The user enters the key at a hidden shell prompt and launches TGSearch with the variable set only for that process.
3. Application startup reads `GEMINI_API_KEY` from the environment.
4. The Gemini client sends an HTTPS POST request to `https://generativelanguage.googleapis.com/v1beta/interactions`.
5. The key is sent in the `x-goog-api-key` HTTP header.
6. The request selects `gemini-3.8-flash` and enables the built-in `google_search` tool.
7. The request sets `store: false` to ask for a stateless interaction that is not retained as server-side conversation history.
8. Gemini performs Google Search grounding and returns model output steps containing text and URL citation annotations.
9. TGSearch extracts the answer and unique HTTP/HTTPS source URLs for display in the terminal.

## Components

- **Search provider interface:** provider-neutral `Search(ctx, query)` contract and normalized response/citation types.
- **Gemini client:** validates input, builds the Interactions API request, adds Google Search, attaches the API key, enforces an HTTP timeout, and parses grounded text and citations.
- **Application startup:** reads `GEMINI_API_KEY` and injects the provider into the UI.
- **UI:** shows the Gemini answer, source citations, request status, and common API errors.
- **GitHub Actions:** runs unit tests and static analysis without requiring a real API key.

## Current credential handling

- The key is read from the process environment.
- It is not stored in SQLite, config files, logs, request URLs, or source code.
- The client sends it only in the `x-goog-api-key` HTTPS header.
- Error handling does not print the provider response body or authentication header.
- The recommended Fish setup uses hidden input and scopes the variable to the application process.
- Requests set `store: false` to avoid retaining each interaction as server-side conversation history.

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
- Clearly distinguish local credential deletion from provider-side key revocation.

## References

- [Google AI Studio API keys](https://aistudio.google.com/api-keys)
- [Gemini API getting started](https://ai.google.dev/gemini-api/docs/get-started)
- [Google Search grounding](https://ai.google.dev/gemini-api/docs/google-search)
- [Gemini Interactions API streaming and response format](https://ai.google.dev/gemini-api/docs/streaming)
- [Secret Service API specification](https://specifications.freedesktop.org/secret-service/latest/)
- [Go keyring library](https://github.com/zalando/go-keyring)
