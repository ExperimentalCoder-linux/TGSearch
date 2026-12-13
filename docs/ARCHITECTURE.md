# TGSearch architecture

## Application flow

```text
cmd/tgsearch
    |
    +-- auth subcommand?
    |      |
    |      +-- auth set / status / remove
    |              |
    |              +-- auth.Store
    |                      |
    |                      +-- Secret Service (D-Bus)
    |
    +-- read Gemini key from Secret Service
    |
    +-- create Gemini provider
    |
    +-- start Bubble Tea v2 program
             |
             +-- Search tab
             |     |
             |     +-- asynchronous search command
             |             |
             |             +-- search.Provider
             |                     |
             |                     +-- Gemini Interactions API
             |                             |
             |                             +-- Google Search tool
             |
             +-- Sources tab
             +-- History tab
             +-- Settings tab
```

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| `cmd/tgsearch` | Process startup, auth command dispatch, and dependency wiring |
| `internal/auth` | Provider credential storage contract |
| `internal/auth/secretservice` | Secret Service keyring adapter |
| `internal/auth/command` | Login, status, and local credential removal commands |
| `internal/ui` | Bubble Tea model, keyboard handling, rendering, and UI state |
| `internal/search` | Provider interface, grounded response, and citation types |
| `internal/search/gemini` | Gemini Interactions API request, Google Search tool configuration, response parsing, and error mapping |

## Credential flow

The application uses a fixed Secret Service service/account pair for the Gemini key. The UI and Gemini HTTP client do not know the keyring implementation. Only the startup wiring retrieves the key and injects it into the Gemini provider.

The auth command reads the secret from `/dev/tty` without echoing it. The storage adapter writes it to the user's Secret Service collection. Tests replace this backend with an in-memory implementation.

## Search provider contract

The UI depends on the provider interface rather than a specific vendor. The provider accepts a context so callers can enforce a deadline and cancel work. Network requests do not run inside the UI update loop; Bubble Tea commands perform them asynchronously and return a message to update the model.

## Gemini and Google Search

TGSearch calls the Gemini Interactions API with the `google_search` tool enabled. Gemini performs the web search and returns a generated answer together with citation annotations. TGSearch displays those citations as source links.

The request sets `store: false` so the interaction is stateless and is not retained as server-side interaction history.

## Full-screen terminal behavior

The UI returns a Bubble Tea view with `AltScreen` enabled. This uses the terminal's alternate screen buffer, giving the application the full terminal window without permanently replacing the shell's normal screen contents.

## Current limitations

- Gemini 3.8 Flash with Google Search grounding is the only implemented provider.
- Local credential storage requires an active Secret Service provider on the user's session D-Bus.
- Search history is not persisted.
- Source selection is visual only; opening a selected source from inside the UI is not yet wired.
