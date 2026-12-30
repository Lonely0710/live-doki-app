package config

// CachePath is the file of the announcements from the last sync. It sits
// next to the user's sources.yaml.
func CachePath() (string, error) {
	return dataPath("cache.json")
}

// AvatarCachePath is the file of the public artist pictures. It sits next
// to the user's sources.yaml, and contains no user data.
func AvatarCachePath() (string, error) {
	return dataPath("avatars.json")
}

// BrandCachePath is the file of the public official-site logos, icons, and
// key visuals. It sits next to the user's sources.yaml, and contains no user data.
func BrandCachePath() (string, error) {
	return dataPath("brands.json")
}

// WallArtCachePath keeps public music-wall thumbnails separate from avatars.
func WallArtCachePath() (string, error) {
	return dataPath("wall-art.json")
}
