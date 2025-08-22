package config

import "os"

var Config = struct {
	DB         string
	CatRootUrl string
}{
	DB:         os.Getenv("DB_URL"),
	CatRootUrl: os.Getenv("CAT_CLIENT_ROOT_URL"),
}
