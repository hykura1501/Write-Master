package crawler

import "os"

// getSessionCookieFromEnv gets session cookie from environment variable
func getSessionCookieFromEnv() string {
	// Try to get from environment variable
	// Default cookie value (can be overridden via SESSION_COOKIE env var)
	defaultCookie := "_datpmt_english_session=sxrfgdcqrou4K92F2Yt%2BG75QfeWuTMbkbk4XOl%2FyN%2BgDJwWGNOpvciT%2FLN9Y3Sy2WZ8KM22OlV59wPv9aAyQ%2BcMYeWg0OV6xMKY3EGydJpinYBlpU9vVDgGHx33ewoRJR7r%2BzzL2vSKWl9gUWBfgWgIXFZtzbxZxim%2F%2Bdvqy1fP3rfKpXx9iAeDjZAtT5koeuOAOj7UkKYJOQwaYc9dRLS6dr0vzvf7kzDvOihLdN19hOUsYYBuSjmAIWWQ%2FJ0gFyl83YgGTH5A1V7ZfqtkQk19Ik1a8XYIjZLgSZXGZ8%2FVRThq%2FoqBlQRoJj9O%2Fqlh8vUU3gYQLC83W1caPN42uNO6wuwnQT%2FKE%2FWYZ8h9OfrbcAiU%2FgOn9QO2ObMTJaOxo5uijShtEqMn9B8PDlVIwe20O05Na0dteJNMnDGkUkjBqmRIA6StpPlN%2BAGr2kh%2F6JQW46jf0f1SUjaC8YvwOPtIr3Gc%2BqbfDnSJJyh9Dyjdmx0tobnxu3yww13rvW2s9%2B8g%2BOsAIGTkMkASpXiR%2BeCn5D60P710%3D--UmFmMxfMevykXXoi--yzGECvS2N5RXdGXyILoITw%3D%3D"

	// Check environment variable first
	if cookie := os.Getenv("SESSION_COOKIE"); cookie != "" {
		return cookie
	}
	return defaultCookie
}
