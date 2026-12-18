package foundation

const (
	RunPath = "/run/gd-tools"
)

var (
	Version = "dev"
	Date    = "today"
)

func GetVersion() string {
	return Version
}

func GetDate() string {
	return Date
}
