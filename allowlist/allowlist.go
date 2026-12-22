// Package allowlist reads the closed membership list. The file is not part of the repository.
package allowlist

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// List is a fixed set of handles allowed to create a profile.
type List struct {
	admin map[string]bool
	names map[string]bool
}

// Load reads path. Each non-empty line is a handle, optionally followed by "admin".
// Lines starting with # are comments.
func Load(path string) (*List, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	l := &List{admin: map[string]bool{}, names: map[string]bool{}}
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		handle := strings.ToLower(fields[0])
		if err := valid(handle); err != nil {
			return nil, fmt.Errorf("allowlist %s:%d: %w", path, lineNo, err)
		}
		admin := false
		if len(fields) == 2 && fields[1] == "admin" {
			admin = true
		} else if len(fields) != 1 {
			return nil, fmt.Errorf("allowlist %s:%d: expected handle or \"handle admin\"", path, lineNo)
		}
		l.names[handle] = true
		if admin {
			l.admin[handle] = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(l.names) == 0 {
		return nil, fmt.Errorf("allowlist %s is empty", path)
	}
	return l, nil
}

// Allows reports whether handle may create a profile.
func (l *List) Allows(handle string) bool {
	if l == nil {
		return false
	}
	return l.names[strings.ToLower(strings.TrimSpace(handle))]
}

// Admin reports whether a new profile for handle is an admin.
func (l *List) Admin(handle string) bool {
	if l == nil {
		return false
	}
	return l.admin[strings.ToLower(strings.TrimSpace(handle))]
}

func valid(handle string) error {
	if len(handle) < 2 || len(handle) > 30 {
		return fmt.Errorf("bad handle")
	}
	for _, r := range handle {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return fmt.Errorf("bad handle")
		}
	}
	return nil
}
