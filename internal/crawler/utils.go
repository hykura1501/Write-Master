package crawler

import "os"

// getSessionCookieFromEnv gets session cookie from environment variable
func getSessionCookieFromEnv() string {
	// Try to get from environment variable
	// Default cookie value (can be overridden via SESSION_COOKIE env var)
	defaultCookie := "_datpmt_english_session=9u05BOOgJIuLPFK8u1%2BzSi2kwXDeL7noL3GvGmjCoe3dIHh1vbmIOCJihtaMlb9cyFsxYwjDqnZ3mYl3eV%2F1rJ4CwtTtVNWfpFIWdCAr6PPqnmV5wKhDyE1rYIqdbEV4ibogtfkyIocPoaOPka3x5o3aSMgvNnwb9XnqtlHPkhHoKbl6WXa6vTnNUa9XcHu%2FE9zEQ00CoFvbtKFChzc2hhgiJQZyNd3XR0fEJDY8M9kF%2FGteZgOzsLjjUYpmHEtR7Dx%2BOhByrriNURU1T0%2BYyCRmkIl7ZRI9V9YztNWzGwtopy%2FcaxHIQsx%2BmOk%2F3xJnQgMWZ4%2FJtXd10yM2F%2BU504qC7IoycWMfmjADWgfParZKb7zo0YD%2FOM%2BYa5m63zwoeU3nhINDu5J4rC5yly53KvB%2FVQTE2xo5xRvLwRgKkXko5zAEgloBgj%2Bb8x1g8%2FMGo0ZGreXxrxeLrInWNyG1k4W5ZAICGBvVwPsDtt7h5bX3sjMsXl422YslImVx5W5X9EwBVR5hs91r7n5cYje%2F1GuABoviyi%2BPCMInFEEOObQxen9THiB%2FrD0a4UdASF0NjeVc--faeLvwYrncZzj3Xd--SniDsDkveLPoqkn%2BqtkXRQ%3D%3D"

	// Check environment variable first
	if cookie := os.Getenv("SESSION_COOKIE"); cookie != "" {
		return cookie
	}
	return defaultCookie
}
