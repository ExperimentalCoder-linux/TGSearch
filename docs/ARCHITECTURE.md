# TGSearch architecture

## Application flow

```text
cmd/tgsearch
    |
    +-- reads GEMINI_API_KEY
    |
    +-- creates Gemini search provider
    |
    +-- starts Bubble Tea v2 program
             |
             +-- Search tab
             |     |
             |     +-- asynchronous search command
             |             |
             |             +-- search.Provider interface
             |                     |
             |                     +-- Gemini HTTP client
             |                             |
             |                             +-- Gemini Interactions API
             |                                     |
             |                                     +-- Google Search tool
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
| `internal/search` | Provider interface, grounded response, and citation types |
| `internal/search/gemini` | Gemini Interactions API request, Google Search tool configuration, response parsing, and error mapping |

## Search provider contract

The UI depends on the provider interface rather than a specific vendor. A search-capable provider implements the `Name` and `Search` methods and can be injected during startup.

The provider accepts a context so callers can enforce a deadline and cancel work. Network requests do not run inside the UI update loop; Bubble Tea commands perform them asynchronously and return a message to update the model.

## Gemini and Google Search

TGSearch calls the Gemini Interactions API with the `google_search` tool enabled. Gemini performs the web search and returns a generated answer together with citation annotations. TGSearch displays those citations as source links.

The request sets `store: false` so the interaction is stateless and is not retained as server-side interaction history.

## Full-screen terminal behavior

The UI returns a Bubble Tea view with `AltScreen` enabled. This uses the terminal's alternate screen buffer, giving the application the full terminal window without permanently replacing the shell's normal screen contents.

## Current limitations

- Gemini 3.8 Flash with Google Search grounding is the only implemented provider.
- Credentials currently come from `GEMINI_API_KEY`; Secret Service arrives in Stage 3.
- Search history is not persisted.
- Source selection is visual only; opening a selected source from inside the UI is not yet wired.
- Google Search grounding availability and price depend on model and API tier.
