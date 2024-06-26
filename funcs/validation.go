package ascii

func IsBannerValid(banner string) bool {
	validBanners := []string{"standard", "shadow", "tinkertoy"}
	for _, validBanner := range validBanners {
		if banner == validBanner {
			return true
		}
	}
	return false
}
