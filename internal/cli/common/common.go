package common

import (
	"fmt"
	"os"
	"strings"

	"github.com/stoewer/go-strcase"
	"golang.org/x/mod/semver"

	"github.com/agentregistry-dev/agentregistry/internal/cli/mcp/manifest"
	"github.com/agentregistry-dev/agentregistry/pkg/printer"
	versionpkg "github.com/agentregistry-dev/agentregistry/pkg/version"
)

const DefaultUserName = "user"

// DefaultMCPPort is the port the registry serves its MCP endpoint on by default.
const DefaultMCPPort = "31313"

// DefaultDockerRegistry is the registry used for local image references.
const DefaultDockerRegistry = "localhost:5001"

// BuildLocalImageName constructs a local Docker image name from a project name and version.
// Returns format: "kebab-case-name:version"
func BuildLocalImageName(name, version string) string {
	if version == "" {
		version = "latest"
	}
	return fmt.Sprintf("%s:%s", strcase.KebabCase(name), version)
}

// BuildRegistryImageName constructs a full Docker registry image reference.
// Returns format: "registry-url/kebab-case-name:version"
func BuildRegistryImageName(registryURL, name, version string) string {
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(registryURL, "/"), BuildLocalImageName(name, version))
}

// ValidateProjectDir checks if the provided project directory exists and is a directory.
func ValidateProjectDir(projectDir string) error {
	info, err := os.Stat(projectDir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("project directory does not exist: %s", projectDir)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("project directory is not a directory: %s", projectDir)
	}
	return nil
}

// GetImageNameFromManifest loads the project manifest and
// constructs a Docker image name in the format "kebab-case-name:version".
func GetImageNameFromManifest(loader manifest.ManifestLoader) (string, error) {
	if !loader.Exists() {
		return "", fmt.Errorf(
			"manifest not found")
	}

	projectManifest, err := loader.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load project manifest: %w", err)
	}

	return BuildLocalImageName(projectManifest.Name, projectManifest.Version), nil
}

func BuildMCPServerRegistryName(author, name string) string {
	if author == "" {
		printer.PrintInfo(fmt.Sprintf("Author not specified, defaulting to '%s'", DefaultUserName))
		author = DefaultUserName
	}
	return fmt.Sprintf("%s/%s", strings.ToLower(author), strings.ToLower(name))
}

// ResolveVersion returns the version to use based on priority: flag > manifest > "latest".
func ResolveVersion(flagVersion, manifestVersion string) string {
	if flagVersion != "" {
		return flagVersion
	}
	if manifestVersion != "" {
		return manifestVersion
	}
	return "latest"
}

// FormatVersionForDisplay adds a leading "v" only for valid semver values.
// Non-semver labels are returned unchanged.
func FormatVersionForDisplay(version string) string {
	versionWithV := versionpkg.EnsureVPrefix(version)
	if !semver.IsValid(versionWithV) {
		return version
	}
	return versionWithV
}
