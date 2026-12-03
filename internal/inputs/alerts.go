package inputs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// ReadAlertRule reads a rule as JSON from path, or from stdin when path is "-"; the platform validates it.
func ReadAlertRule(path string, stdin io.Reader) (json.RawMessage, error) {
	var raw []byte
	var err error
	if path == "-" {
		raw, err = io.ReadAll(stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read alert rule: %w", err)
	}
	if !json.Valid(raw) {
		return nil, errors.New("the alert rule is not valid JSON")
	}
	return raw, nil
}
