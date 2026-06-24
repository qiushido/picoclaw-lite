// PicoClaw - Ultra-lightweight personal AI agent
// License: MIT
//
// Copyright (c) 2026 PicoClaw contributors

package config

import (
	"os"
	"path/filepath"

	"github.com/qiushido/picoclaw-lite/pkg"
)

// Runtime environment variable keys for the picoclaw-lite process.
// These control the location of files and binaries at runtime and are read
// directly via os.Getenv / os.LookupEnv. All picoclaw-lite-specific keys use the
// PICOCLAW_LITE_ prefix. Reference these constants instead of inline string
// literals to keep all supported knobs visible in one place and to prevent
// typos.
const (
	// EnvHome overrides the base directory for all picoclaw-lite data
	// (config, workspace, skills, auth store, …).
	// Default: ~/.picoclaw-lite
	EnvHome = "PICOCLAW_LITE_HOME"

	// EnvConfig overrides the full path to the JSON config file.
	// Default: $PICOCLAW_LITE_HOME/config.json
	EnvConfig = "PICOCLAW_LITE_CONFIG"

	// EnvBuiltinSkills overrides the directory from which built-in
	// skills are loaded.
	// Default: <cwd>/skills
	EnvBuiltinSkills = "PICOCLAW_LITE_BUILTIN_SKILLS"

	// EnvBinary overrides the path to the picoclaw-lite executable.
	// Used by the web launcher when spawning the gateway subprocess.
	// Default: resolved from the same directory as the current executable.
	EnvBinary = "PICOCLAW_LITE_BINARY"

	// EnvGatewayHost overrides the host address for the gateway server.
	// Default: "localhost"
	EnvGatewayHost = "PICOCLAW_LITE_GATEWAY_HOST"
)

func GetHome() string {
	homePath, _ := os.UserHomeDir()
	if picoclaw_liteHome := os.Getenv(EnvHome); picoclaw_liteHome != "" {
		homePath = picoclaw_liteHome
	} else if homePath != "" {
		homePath = filepath.Join(homePath, pkg.DefaultPicoClawHome)
	}
	if homePath == "" {
		homePath = "."
	}
	return homePath
}
