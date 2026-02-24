package config

import "time"

type JWTConfig struct {
	Secret string
	Expiry time.Duration
	Issuer string
}

var JWT JWTConfig

func initJWTConfig() {
	JWT = JWTConfig{
		Secret: mustGetString("JWT_SECRET"),
		Expiry: mustGetDurationMinute("JWT_EXPIRY_MINUTE"),
		Issuer: mustGetString("JWT_ISSUER"),
	}
}
