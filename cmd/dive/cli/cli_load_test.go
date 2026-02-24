package cli

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_LoadImage(t *testing.T) {
	image := "busybox:1.37.0@sha256:ad9fa4d07136a83e69a54ef00102f579d04eba431932de3b0f098cc5d5948f9f"
	archive := repoPath(t, ".data/test-docker-image.tar")

	t.Run("from docker engine", func(t *testing.T) {
		if _, err := exec.LookPath("docker"); err != nil {
			t.Skip("docker not installed, skipping test")
		}
		if err := exec.Command("docker", "info").Run(); err != nil {
			t.Skip("Docker daemon not available, skipping test")
		}
		runWithCombinedOutput(t, fmt.Sprintf("docker://%s", image))
	})

	t.Run("from docker engine (flag)", func(t *testing.T) {
		if _, err := exec.LookPath("docker"); err != nil {
			t.Skip("docker not installed, skipping test")
		}
		if err := exec.Command("docker", "info").Run(); err != nil {
			t.Skip("Docker daemon not available, skipping test")
		}

		runWithCombinedOutput(t, fmt.Sprintf("--source docker %s", image))
	})

	t.Run("from podman engine", func(t *testing.T) {
		if _, err := exec.LookPath("podman"); err != nil {
			t.Skip("podman not installed, skipping test")
		}
		// pull the image from podman first
		require.NoError(t, exec.Command("podman", "pull", image).Run())

		runWithCombinedOutput(t, fmt.Sprintf("podman://%s", image))
	})

	t.Run("from podman engine (flag)", func(t *testing.T) {
		if _, err := exec.LookPath("podman"); err != nil {
			t.Skip("podman not installed, skipping test")
		}

		// pull the image from podman first
		require.NoError(t, exec.Command("podman", "pull", image).Run())

		runWithCombinedOutput(t, fmt.Sprintf("--source podman %s", image))
	})

	t.Run("from archive", func(t *testing.T) {
		runWithCombinedOutput(t, fmt.Sprintf("docker-archive://%s", archive))
	})

	t.Run("from archive (flag)", func(t *testing.T) {
		runWithCombinedOutput(t, fmt.Sprintf("--source docker-archive %s", archive))
	})
}

func runWithCombinedOutput(t testing.TB, cmd string) {
	t.Helper()
	rootCmd := getTestCommand(t, cmd)
	combined := Capture().WithStdout().WithStderr().Run(t, func() {
		require.NoError(t, rootCmd.Execute())
	})

	assertLoadOutput(t, combined)
}

func assertLoadOutput(t testing.TB, combined string) {
	t.Helper()
	assert.Contains(t, combined, "Loading image")
	assert.Contains(t, combined, "Analyzing image")
	assert.Contains(t, combined, "Evaluating image")
	// Normalize archive path in output for reproducible snapshots
	combined = pathNormalizeRe.ReplaceAllString(combined, ".data/test-docker-image.tar")
	snaps.MatchSnapshot(t, combined)
}

var pathNormalizeRe = regexp.MustCompile(`[^\s]+\.data/test-docker-image\.tar`)

func Test_FetchFailure(t *testing.T) {
	t.Run("nonexistent image", func(t *testing.T) {
		rootCmd := getTestCommand(t, "docker:wagoodman/nonexistent/image:tag")
		combined := Capture().WithStdout().WithStderr().Run(t, func() {
			err := rootCmd.Execute()
			require.Error(t, err)
			// stereoscope reports "cannot load image: unable to detect input..."; docker reports "Error response from daemon"
			assert.Contains(t, err.Error(), "cannot load image:")
			assert.True(t, strings.Contains(err.Error(), "unable to detect input") || strings.Contains(err.Error(), "Error response from daemon"), "expected stereoscope or docker error")
		})

		assert.Contains(t, combined, "Loading image")

		snaps.MatchSnapshot(t, combined)
	})

	t.Run("invalid image name", func(t *testing.T) {
		rootCmd := getTestCommand(t, "docker:///wagoodman/invalid:image:format")
		combined := Capture().WithStdout().WithStderr().Run(t, func() {
			err := rootCmd.Execute()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "cannot load image:")
			assert.True(t, strings.Contains(err.Error(), "unable to detect input") || strings.Contains(err.Error(), "Error response from daemon"), "expected stereoscope or docker error")
		})

		assert.Contains(t, combined, "Loading image")

		snaps.MatchSnapshot(t, combined)
	})
}

func cd(t testing.TB, to string) {
	t.Helper()
	from, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(to))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(from))
	})
}
