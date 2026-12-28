//go:build windows

package winrt

import "budsdeck/internal/profile"

// isX8iName keeps the name-matching rule in one place for the discovery layer.
func isX8iName(name string) bool { return profile.LooksLikeX8i(name) }
