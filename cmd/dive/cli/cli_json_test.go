package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_JsonOutput(t *testing.T) {
	t.Run("json output", func(t *testing.T) {
		if _, err := exec.LookPath("docker"); err != nil {
			t.Skip("docker not installed, skipping test")
		}
		if err := exec.Command("docker", "info").Run(); err != nil {
			t.Skip("Docker daemon not available, skipping test")
		}

		dest := t.TempDir()
		file := filepath.Join(dest, "output.json")
		rootCmd := getTestCommand(t, "busybox:1.37.0@sha256:ad9fa4d07136a83e69a54ef00102f579d04eba431932de3b0f098cc5d5948f9f --json "+file)
		combined := Capture().WithStdout().WithStderr().Run(t, func() {
			require.NoError(t, rootCmd.Execute())
		})

		assert.Contains(t, combined, "Exporting details")
		assert.Contains(t, combined, "file")

		contents, err := os.ReadFile(file)
		require.NoError(t, err)

		snaps.MatchJSON(t, contents)
	})
}
