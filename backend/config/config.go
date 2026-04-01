package config

type Config struct {
	Port      string
	DBPath    string
	JWTSecret string
	AESKey    string // 32 bytes hex for AES-256
	AdminUser string
	AdminPass string
}

var Cfg *Config

func Init() {
	Cfg = &Config{
		Port:      ":8080",
		DBPath:    "../data/fh5.db",
		JWTSecret: envOrDefault("JWT_SECRET", "dXp2aG85M2pma3ZubHNoYWs5ZjN2bmFtZTEyMzQ1Njc4OTBxcnd0ZXl6eGN2Ym5t"),
		AdminUser: envOrDefault("ADMIN_USER", "admin"),
		AdminPass: envOrDefault("ADMIN_PASS", "admin123"),
	}
}

func envOrDefault(_, defaultVal string) string {
	// In production, read from environment variables
	// For now, return defaults
	return defaultVal
}
