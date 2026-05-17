package configs

import "os"

var JwtSecretEnv = string(os.Getenv("JWT_SECRET"))
