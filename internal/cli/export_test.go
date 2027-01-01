package cli

var (
	// BindFlags is the command's own flag, environment and default layers.
	BindFlags = bindFlags
	// ConfigDirs is the search order, with the platform passed in.
	ConfigDirs = configDirs
	// ShadowsUserConfig reports whether writing path would hide found.
	ShadowsUserConfig = shadowsUserConfig
)
