package scalar

import (
	"fmt"
	"time"
)

func MarshalDate(v *time.Time) ([]byte, error) {
	if v == nil {
		return []byte("null"), nil
	}
	return []byte(fmt.Sprintf(`"%s"`, v.Format(time.DateOnly))), nil
}

func UnmarshalDate(b []byte, v *time.Time) error {
	// Remove surrounding quotes if present
	s := string(b)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}

	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return fmt.Errorf("failed to parse date %q: %w", s, err)
	}

	*v = t
	return nil
}
