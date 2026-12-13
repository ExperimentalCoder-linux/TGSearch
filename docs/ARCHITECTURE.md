# TGSearch architecture

## Application flow

```text
cmd/tgsearch
    |
    +-- reads BRAVE_API_KEY
    |
    +-- creates Brave Search provider
    |
    +-- starts Bubble Tea v2 program
             |
             +-- Search tab
             |     |
             |     +-- asynchronous search command
             |             |
             |             +-- search.Provider interface
             |                     |
             |                     +-- Brave HTTP client
             |                             |
             |                             +-- Brave Search Web API
             |
             +-- Sources tab
             +-- History tab
             +-- Settings tab
```

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| `cmd/tgsearch` | Process startup and dependency wiring |
| `internal/ui` | Bubble Tea model, keyboard handling, rendering, and UI state |
| `internal/search` | Provider interface and normalized search result |
| `internal/search/brave` | Brave API request, response parsing, and error mapping |

## Search provider contract

The application UI depends on the provider interface rather than an individual vendor. A new provider can implement the same `Name` and `Search` methods and be injected during startup.

The provider accepts a context so callers can enforce a deadline and cancel work. Network requests do not run inside the UI update loop; Bubble Tea commands perform them asynchronously and return a message to update the model.

## Full-screen terminal behavior

The UI returns a Bubble Tea view with `AltScreen` enabled. This uses the terminal's alternate screen buffer, giving the application the full terminal window without permanently replacing the shell's normal screen contents.

## Current limitations

- Brave Search is the only implemented search provider.
- Credentials currently come from `BRAVE_API_KEY`; Secret Service arrives in Stage 3.
- Results are held in memory and are not persisted.
- The AI response pipeline is not implemented.
- Result selection is visual only; opening a result is not yet wired.
