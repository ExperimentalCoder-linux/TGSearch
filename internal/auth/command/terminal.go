package command

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

// ReadHiddenSecret opens the controlling terminal directly and reads a key
// without echoing characters. It works even if stdin has been redirected.
func ReadHiddenSecret() ([]byte, error) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, errors.New("no controlling terminal available; run this command from a terminal")
	}
	defer tty.Close()

	fd := int(tty.Fd())
	if !term.IsTerminal(fd) {
		return nil, errors.New("controlling terminal is not interactive")
	}

	if _, err := fmt.Fprint(tty, "Paste Gemini API key (input hidden): "); err != nil {
		return nil, err
	}
	secret, readErr := term.ReadPassword(fd)
	_, writeErr := fmt.Fprintln(tty)
	if readErr != nil {
		return nil, readErr
	}
	if writeErr != nil {
		wipe(secret)
		return nil, writeErr
	}
	return secret, nil
}
