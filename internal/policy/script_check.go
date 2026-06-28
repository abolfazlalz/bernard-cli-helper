package policy

import (
    "fmt"
    "strings"
)

var deniedPatterns = []string{
    "rm -rf /",
    ":(){ :|:& };:",
    "mkfs",
    "dd if=",
    "shutdown",
    "reboot",
}

func ValidateScript(script string) error {
    lower := strings.ToLower(script)
    for _, pattern := range deniedPatterns {
        if strings.Contains(lower, strings.ToLower(pattern)) {
            return fmt.Errorf("script contains denied pattern: %s", pattern)
        }
    }
    return nil
}
