# Authentication and credential storage

## Current implementation

TGSearch uses one Gemini API key for the Gemini model and its built-in Google Search grounding tool. It does not use a Brave Search API key.

On Linux, the key is stored in the user's Secret Service collection through D-Bus using `github.com/zalando/go-keyring`.

## Commands

- `tgsearch auth set`: read a key with terminal echo disabled and save it to Secret Service.
- `tgsearch auth status`: report whether a key is stored without displaying it.
- `tgsearch auth remove`: delete the local key from Secret Service.

The terminal input helper opens `/dev/tty` and uses `golang.org/x/term.ReadPassword`. This avoids echoing the key and works even when standard input is redirected.

## Storage identifiers

The Secret Service item uses:

- Service: `com.experimentalcoder.TGSearch`
- Account: `gemini-api-key`

These identify the item in the keyring. The API key itself is the secret value.

## Startup and request flow

1. TGSearch opens the user's Secret Service collection through the session D-Bus.
2. It retrieves the Gemini API key using the fixed service and account identifiers.
3. If no key exists, the TUI displays the `tgsearch auth set` instruction.
4. The Gemini provider receives the key in memory.
5. The provider sends an HTTPS POST to `https://generativelanguage.googleapis.com/v1beta/interactions`.
6. The key is sent in the `x-goog-api-key` HTTP header.
7. The request enables the `google_search` tool and sets `store: false`.
8. Gemini returns generated text and URL citation annotations, which TGSearch displays.

## Credential handling

- The key is not stored in the repository, environment variables, ordinary config files, or SQLite.
- The key is not printed by `auth set`, `auth status`, or application logs.
- The key is only read into memory at startup and supplied to the HTTPS API request.
- The command zeroes the temporary byte buffer after saving. Go strings and garbage-collected copies cannot be guaranteed to be erased immediately from process memory.
- `auth remove` deletes the local Secret Service entry only. It does not revoke the key at Google.
- `store: false` requests stateless Interactions API processing and disables server-side interaction-history storage. It does not replace reviewing Google's API data handling terms.

## Linux dependencies

- GNOME Keyring implements the freedesktop Secret Service D-Bus API.
- `libsecret` includes `secret-tool` for diagnostics.
- Seahorse can inspect the keyring and create the default `login` collection.

On Arch Linux:

```bash
sudo pacman -S gnome-keyring libsecret seahorse
systemctl --user status gnome-keyring-daemon.service
```

The ArchWiki notes that GNOME Keyring normally starts through a systemd user service and that SDDM has the required PAM integration in a standard setup.

## Tests

Tests inject an in-memory backend. They do not require a running D-Bus session, real keyring, or real Gemini API key.

## References

- [Google AI Studio API keys](https://aistudio.google.com/api-keys)
- [Gemini API getting started](https://ai.google.dev/gemini-api/docs/get-started)
- [Google Search grounding](https://ai.google.dev/gemini-api/docs/google-search)
- [Gemini Interactions API](https://ai.google.dev/api/interactions)
- [go-keyring](https://github.com/zalando/go-keyring)
- [Go terminal password input](https://pkg.go.dev/golang.org/x/term#ReadPassword)
- [ArchWiki: GNOME Keyring](https://wiki.archlinux.org/title/GNOME/Keyring)
