package command

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/ExperimentalCoder-linux/TGSearch/internal/auth"
)

// Store is the credential storage required by the auth subcommands.
type Store interface {
	SaveGeminiKey(key string) error
	GetGeminiKey() (string, error)
	DeleteGeminiKey() error
}

// SecretReader obtains a credential without echoing it to the terminal.
type SecretReader func() ([]byte, error)

// Run executes one auth subcommand. The key itself is never written to output.
func Run(args []string, store Store, output io.Writer, readSecret SecretReader) error {
	if len(args) == 0 {
		return errors.New("usage: tgsearch auth <set|status|remove>")
	}

	switch args[0] {
	case "set":
		if len(args) != 1 {
			return errors.New("usage: tgsearch auth set")
		}
		if readSecret == nil {
			return errors.New("hidden terminal input is unavailable")
		}

		secret, err := readSecret()
		if err != nil {
			return fmt.Errorf("read Gemini API key: %w", err)
		}
		defer wipe(secret)

		key := strings.TrimSpace(string(secret))
		if key == "" {
			return errors.New("Gemini API key cannot be empty")
		}
		if err := store.SaveGeminiKey(key); err != nil {
			return fmt.Errorf("save Gemini API key to Secret Service: %w", err)
		}
		_, err = fmt.Fprintln(output, "Gemini API key saved in Secret Service.")
		return err

	case "status":
		if len(args) != 1 {
			return errors.New("usage: tgsearch auth status")
		}
		_, err := store.GetGeminiKey()
		switch {
		case errors.Is(err, auth.ErrCredentialNotFound):
			_, writeErr := fmt.Fprintln(output, "No Gemini API key is saved.")
			return writeErr
		case err != nil:
			return fmt.Errorf("check Secret Service: %w", err)
		default:
			_, writeErr := fmt.Fprintln(output, "Gemini API key is saved in Secret Service.")
			return writeErr
		}

	case "remove":
		if len(args) != 1 {
			return errors.New("usage: tgsearch auth remove")
		}
		if err := store.DeleteGeminiKey(); err != nil {
			return fmt.Errorf("remove Gemini API key from Secret Service: %w", err)
		}
		_, err := fmt.Fprintln(output, "Gemini API key removed from this device.")
		return err

	default:
		return errors.New("unknown auth command; use set, status, or remove")
	}
}

func wipe(secret []byte) {
	for i := range secret {
		secret[i] = 0
	}
}
