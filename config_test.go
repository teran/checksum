package main

import (
	"os"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// setArgs swaps os.Args for the duration of the test and restores it after.
func setArgs(t *testing.T, args []string) {
	t.Helper()

	old := os.Args
	os.Args = args
	t.Cleanup(func() { os.Args = old })
}

func TestNewConfigWithExplicitFlags(t *testing.T) {
	setArgs(t, []string{
		"checksum",
		"--database", "/tmp/checksum-test.db",
		"--concurrency", "4",
		"--pattern", `.(raw|cr2)$`,
		"--datadir", "/tmp/datadir",
		"--progressbar",
	})

	c := newConfig()
	require.NotNil(t, c)
	require.Equal(t, "/tmp/checksum-test.db", c.DbPath)
	require.Equal(t, 4, c.Concurrency)
	require.Equal(t, `.(raw|cr2)$`, c.Pattern)
	require.Equal(t, "/tmp/datadir", c.DataDir)
	require.True(t, c.Progressbar)
	require.False(t, c.Version)
}

func TestNewConfigDefaults(t *testing.T) {
	setArgs(t, []string{"checksum", "--database", "/tmp/checksum-test.db"})

	c := newConfig()
	require.NotNil(t, c)
	require.Equal(t, "/tmp/checksum-test.db", c.DbPath)

	// Defaults: concurrency = NumCPU, pattern = default raw pattern.
	require.Equal(t, runtime.NumCPU(), c.Concurrency)
	require.Equal(t, defaultRawFilePattern, c.Pattern)
	require.False(t, c.Progressbar)
}

func TestNewConfigShortFlagAliases(t *testing.T) {
	setArgs(t, []string{"checksum", "-D", "/tmp/checksum-test.db", "-c", "2"})

	c := newConfig()
	require.NotNil(t, c)
	require.Equal(t, "/tmp/checksum-test.db", c.DbPath)
	require.Equal(t, 2, c.Concurrency)
}

func TestConfigMetadata(t *testing.T) {
	old := appVersion
	appVersion = "v1.2.3-test"
	defer func() { appVersion = old }()

	c := &config{}
	m := c.Metadata()
	require.NotNil(t, m)

	meta, ok := m[""]
	require.True(t, ok)
	require.NotEmpty(t, meta.Usage)
	require.NotEmpty(t, meta.Version)
	require.NotEmpty(t, meta.Desc)
	require.Contains(t, meta.Version, appVersion)

	_, ok = m["--concurrency"]
	require.True(t, ok)
	_, ok = m["--pattern"]
	require.True(t, ok)
}
