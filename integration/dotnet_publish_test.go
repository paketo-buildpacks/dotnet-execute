package integration_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/paketo-buildpacks/occam"
)

// dotnetPublish publishes the .NET project found in projectDir by running
// `dotnet publish` inside the given .NET SDK container image, and returns the
// path to a new temporary directory holding the published output.
//
// The project is copied to a temporary directory before publishing so that
// no build artifacts (bin/, obj/) are written into the repository. Running
// the SDK in a container means that no .NET SDK needs to be installed on the
// machine running the integration tests, only Docker (which the tests already
// require).
func dotnetPublish(sdkImage, projectDir string, args ...string) (output string, err error) {
	source, err := occam.Source(projectDir)
	if err != nil {
		return "", err
	}
	defer func() {
		// The copied source is only needed while publishing. If it cannot be
		// removed, report the failure and do not leave the output behind either.
		if removeErr := os.RemoveAll(source); removeErr != nil {
			err = errors.Join(err, removeErr, os.RemoveAll(output))
			output = ""
		}
	}()

	// Make sure stale restore/build outputs checked into the repository do not
	// leak into the published app.
	for _, dir := range []string{"bin", "obj"} {
		err = os.RemoveAll(filepath.Join(source, dir))
		if err != nil {
			return "", err
		}
	}

	output, err = os.MkdirTemp("", "dotnet-publish")
	if err != nil {
		return "", err
	}

	dockerArgs := []string{
		"run", "--rm",
		"--env", "DOTNET_CLI_TELEMETRY_OPTOUT=1",
		"--env", "DOTNET_NOLOGO=1",
		"--env", "DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1",
		"--env", "HOME=/tmp",
		"--env", "DOTNET_CLI_HOME=/tmp",
		"--volume", fmt.Sprintf("%s:/workspace/source", source),
		"--volume", fmt.Sprintf("%s:/workspace/output", output),
		"--workdir", "/workspace/source",
	}

	// Run as the current user so the published files can be cleaned up by the
	// test suite afterwards.
	if uid, gid := os.Getuid(), os.Getgid(); uid >= 0 && gid >= 0 {
		dockerArgs = append(dockerArgs, "--user", strconv.Itoa(uid)+":"+strconv.Itoa(gid))
	}

	dockerArgs = append(dockerArgs, sdkImage, "dotnet", "publish", "--output", "/workspace/output")
	dockerArgs = append(dockerArgs, args...)

	var logs bytes.Buffer
	cmd := exec.Command("docker", dockerArgs...)
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	if err := cmd.Run(); err != nil {
		publishErr := fmt.Errorf("failed to publish %s with %s: %w\n%s", projectDir, sdkImage, err, logs.String())
		return "", errors.Join(publishErr, os.RemoveAll(output))
	}

	return output, nil
}

// linuxRuntimeIdentifier returns the .NET runtime identifier for the Linux
// containers that the built app images run in.
func linuxRuntimeIdentifier() string {
	if runtime.GOARCH == "arm64" {
		return "linux-arm64"
	}
	return "linux-x64"
}
