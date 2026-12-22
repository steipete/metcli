// Package cliopt validates explicit options shared by the CLIs.
package cliopt

import (
	"flag"
	"fmt"
	"strings"
)

func Validate(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("--%s requires a non-empty value", name)
	}
	switch name {
	case "names":
		for part := range strings.SplitSeq(value, ",") {
			if strings.TrimSpace(part) == "" {
				return fmt.Errorf("--names must not contain blank entries")
			}
		}
	case "source":
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "main", "api":
		default:
			return fmt.Errorf("--source must be main or api")
		}
	}
	return nil
}

// Parse keeps the standard flag syntax, but stops a missing string
// value from consuming the next flag. Use --out=--file for a literal.
func Parse(fs *flag.FlagSet, args []string) error {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || arg == "--" || arg == "-" {
			break
		}
		name, value, inline := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		f := fs.Lookup(name)
		if f == nil {
			break
		}
		getter, ok := f.Value.(flag.Getter)
		if !ok {
			break
		}
		switch getter.Get().(type) {
		case bool:
			continue
		case string:
			if !inline {
				i++
				if i == len(args) {
					return fmt.Errorf("--%s requires a value", name)
				}
				value = args[i]
				next, _, _ := strings.Cut(value, "=")
				if strings.HasPrefix(value, "--") || (strings.HasPrefix(next, "-") && (next == "-h" || fs.Lookup(next[1:]) != nil)) {
					return fmt.Errorf("--%s requires a value", name)
				}
			}
			if err := Validate(name, value); err != nil {
				return err
			}
		default:
			if !inline {
				i++
			}
		}
	}
	return fs.Parse(args)
}
