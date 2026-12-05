package platform

const updateDownloadPageURL = "https://github.com/haykeybtw/umbrelladev-switcher/releases/latest"

// OpenUpdateDownloadPage opens the latest GitHub release page in the default browser.
func (p *PlatformService) OpenUpdateDownloadPage() error {
	return OpenURL(updateDownloadPageURL)
}
