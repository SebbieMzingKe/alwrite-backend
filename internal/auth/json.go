package auth

import (
	"encoding/json"
	"fmt"
	"io"
)

func ReadJSON(r io.Reader, v any) error {
	if err := json.NewDecoder(r).Decode(v); err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	return  nil
}