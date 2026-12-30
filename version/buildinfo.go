package version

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
