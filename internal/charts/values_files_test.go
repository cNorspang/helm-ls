package charts_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mrjosh/helm-ls/internal/charts"
	"github.com/stretchr/testify/assert"
	lsp "go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func TestNewValuesFiles(t *testing.T) {
	tempDir := t.TempDir()

	valuesContent := `foo: bar`
	additionalValuesContent := `bar: baz`

	_ = os.WriteFile(filepath.Join(tempDir, "values.yaml"), []byte(valuesContent), 0o644)
	_ = os.WriteFile(filepath.Join(tempDir, "values-additional.yaml"), []byte(additionalValuesContent), 0o644)

	valuesFiles := charts.NewValuesFiles(uri.File(tempDir), "values.yaml", "", "values*.yaml", nil)

	assert.Equal(t, "bar", valuesFiles.MainValuesFile.Values["foo"])
	assert.Equal(t, "baz", valuesFiles.AdditionalValuesFiles[0].Values["bar"])
	assert.Equal(t, 1, len(valuesFiles.AdditionalValuesFiles))
}

func TestGetPositionsForValue(t *testing.T) {
	tempDir := t.TempDir()

	valuesContent := `foo: bar`
	additionalValuesContent := `
other: value
foo: baz`

	_ = os.WriteFile(filepath.Join(tempDir, "values.yaml"), []byte(valuesContent), 0o644)
	_ = os.WriteFile(filepath.Join(tempDir, "values-additional.yaml"), []byte(additionalValuesContent), 0o644)

	valuesFiles := charts.NewValuesFiles(uri.File(tempDir), "values.yaml", "", "values*.yaml", nil)

	assert.Equal(t, []lsp.Location{
		{
			URI:   uri.File(filepath.Join(tempDir, "values.yaml")),
			Range: lsp.Range{Start: lsp.Position{Line: 0, Character: 0}, End: lsp.Position{Line: 0, Character: 3}},
		},
		{
			URI:   uri.File(filepath.Join(tempDir, "values-additional.yaml")),
			Range: lsp.Range{Start: lsp.Position{Line: 2, Character: 0}, End: lsp.Position{Line: 2, Character: 3}},
		},
	}, valuesFiles.GetPositionsForValue([]string{"foo"}))
}

func TestNewValuesFileForLintOverlay(t *testing.T) {
	tempDir := t.TempDir()

	valuesContent := `foo: bar`
	additionalValuesContent := `bar: baz`

	_ = os.WriteFile(filepath.Join(tempDir, "values.yaml"), []byte(valuesContent), 0o644)
	_ = os.WriteFile(filepath.Join(tempDir, "values-additional.yaml"), []byte(additionalValuesContent), 0o644)

	valuesFiles := charts.NewValuesFiles(uri.File(tempDir), "values.yaml", "values-additional.yaml", "values*.yaml", nil)

	assert.Equal(t, "baz", valuesFiles.OverlayValuesFile.Values["bar"])
}

func TestNewValuesFileForLintOverlayNewFile(t *testing.T) {
	tempDir := t.TempDir()

	valuesContent := `foo: bar`
	additionalValuesContent := `bar: baz`

	_ = os.WriteFile(filepath.Join(tempDir, "values.yaml"), []byte(valuesContent), 0o644)
	_ = os.WriteFile(filepath.Join(tempDir, "values-additional.yaml"), []byte(additionalValuesContent), 0o644)

	valuesFiles := charts.NewValuesFiles(uri.File(tempDir), "values.yaml", "values-additional.yaml", "", nil)

	assert.Equal(t, "baz", valuesFiles.OverlayValuesFile.Values["bar"])
}

func TestNewValuesFileForLintOverlayPicksFirst(t *testing.T) {
	tempDir := t.TempDir()

	valuesContent := `foo: bar`
	additionalValuesContent := `bar: baz`

	_ = os.WriteFile(filepath.Join(tempDir, "values.yaml"), []byte(valuesContent), 0o644)
	_ = os.WriteFile(filepath.Join(tempDir, "values-additional.yaml"), []byte(additionalValuesContent), 0o644)

	valuesFiles := charts.NewValuesFiles(uri.File(tempDir), "values.yaml", "", "values*.yaml", nil)

	assert.Equal(t, "baz", valuesFiles.OverlayValuesFile.Values["bar"])
}

func TestNewValuesFilesWithHierarchy(t *testing.T) {
	tempDir := t.TempDir()

	_ = os.MkdirAll(filepath.Join(tempDir, "values"), 0o755)
	_ = os.MkdirAll(filepath.Join(tempDir, "..", "configuration", "values"), 0o755)

	_ = os.WriteFile(filepath.Join(tempDir, "values", "dev.yaml"), []byte("replicas: 3\nservice:\n  type: ClusterIP\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tempDir, "..", "configuration", "values", "dev.yaml"), []byte("replicas: 1\nservice:\n  type: LoadBalancer\n"), 0o644)

	valuesFiles := charts.NewValuesFiles(
		uri.File(tempDir),
		"dev.yaml",
		"",
		"",
		[]string{"../configuration/values", "./values"},
	)

	assert.Equal(t, "dev.yaml", filepath.Base(valuesFiles.MainValuesFile.URI.Filename()))
	assert.Equal(t, filepath.Join(tempDir, "..", "configuration", "values", "dev.yaml"), valuesFiles.MainValuesFile.URI.Filename())
	assert.Equal(t, filepath.Join(tempDir, "values", "dev.yaml"), valuesFiles.AdditionalValuesFiles[0].URI.Filename())
	assert.Equal(t, 3, valuesFiles.CoalescedValues()["replicas"])
	assert.Equal(t, "ClusterIP", valuesFiles.CoalescedValues()["service"].(map[string]any)["type"])
}
