package validate

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// CheckUnknownFlags returns error if os.Args contains unknown flag names.
func CheckUnknownFlags() error {
	knownFlags := make(map[string]bool)
	flag.VisitAll(func(f *flag.Flag) {
		knownFlags[f.Name] = true
	})
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]

		if !strings.HasPrefix(arg, "-") {
			continue
		}

		flagName := strings.TrimPrefix(arg, "-")
		flagName = strings.TrimPrefix(flagName, "-")

		if idx := strings.Index(flagName, "="); idx != -1 {
			flagName = flagName[:idx]
		}

		if !knownFlags[flagName] {
			return fmt.Errorf("unknown flag: -%s", flagName)
		}
	}

	return nil
}
