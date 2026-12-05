// Package brand holds the few values that tie this build to the UMBRELLADEV
// fork rather than upstream TcNo Account Switcher. Change Repository to your
// own "owner/repo" and the updater, the version check and the platform
// catalogue all follow it.
package brand

const (
	// Repository is the GitHub "owner/repo" that releases come from.
	Repository = "haykeybtw/umbrelladev-switcher"

	// Branch is the branch the raw files (version.txt, Platforms*.json) are
	// read from.
	Branch = "master"
)

// RawURL returns the raw.githubusercontent.com URL of a file in Repository on
// Branch.
func RawURL(file string) string {
	return "https://raw.githubusercontent.com/" + Repository + "/refs/heads/" + Branch + "/" + file
}
