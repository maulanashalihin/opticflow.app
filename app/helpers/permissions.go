package helpers

import (
	"encoding/json"
	"strings"
)

// MatchPermission checks if a user's permission matches the required permission
// Supports wildcards: "*" (all), "module:*" (all actions in module)
func MatchPermission(required, has string) bool {
	// Wildcard matches everything
	if has == "*" {
		return true
	}

	// Exact match
	if required == has {
		return true
	}

	// Module wildcard (e.g., "pos:*" matches "pos:view", "pos:create", etc.)
	if strings.HasSuffix(has, ":*") {
		module := strings.TrimSuffix(has, ":*")
		return strings.HasPrefix(required, module+":")
	}

	return false
}

// HasPermission checks if the user's permissions include the required permission
func HasPermission(userPermissions []string, required string) bool {
	for _, perm := range userPermissions {
		if MatchPermission(required, perm) {
			return true
		}
	}
	return false
}

// ParsePermissions parses a JSON string into a slice of permission strings
func ParsePermissions(jsonStr string) ([]string, error) {
	var permissions []string
	if err := json.Unmarshal([]byte(jsonStr), &permissions); err != nil {
		return nil, err
	}
	return permissions, nil
}

// MergePermissions merges multiple permission slices into one (deduplicated)
func MergePermissions(permissionSlices ...[]string) []string {
	permissionSet := make(map[string]bool)
	for _, perms := range permissionSlices {
		for _, perm := range perms {
			permissionSet[perm] = true
		}
	}

	permissions := make([]string, 0, len(permissionSet))
	for perm := range permissionSet {
		permissions = append(permissions, perm)
	}

	return permissions
}
