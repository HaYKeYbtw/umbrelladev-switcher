//go:build !production

package updatecheck

import "TcNo-Acc-Switcher/internal/brand"

// updateAPIURL is the fork's plain-text version check: version.txt in the
// repository, first line the latest version, optional second line a message.
// (Upstream asks tcno.co, which would announce TcNo releases instead.)
func updateAPIURL(_ string) string {
	return brand.RawURL("version.txt")
}
