package protocol

// SystemUser describes a system user.
type SystemUser struct {
	Name    string   `json:"name"`
	Comment string   `json:"comment"`
	System  bool     `json:"system"`
	Shell   string   `json:"shell"`
	HomeDir string   `json:"home_dir"`
	Groups  []string `json:"groups"`
}

// UserID describes the return type for Response.
type UserID struct {
	Name string `json:"name"`
	UID  string `json:"uid"`
	GID  string `json:"gid"`
}

// RunAsUser describes a command to execute as a specific user.
type RunAsUser struct {
	User string   `json:"user"`
	Cmd  string   `json:"cmd"`
	Path string   `json:"path"`
	Args []string `json:"args"`
}
