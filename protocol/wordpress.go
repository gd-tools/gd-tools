package protocol

import "time"

const WordPressReadinessTimeout = 25 * time.Second

type WordPress struct {
	FQDN       string `json:"fqdn"`
	PublicHost string `json:"public_host"`
	Port       int    `json:"port"`
}
