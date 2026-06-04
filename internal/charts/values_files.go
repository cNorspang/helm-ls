package charts

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/mrjosh/helm-ls/internal/util"
	lsp "go.lsp.dev/protocol"
	"helm.sh/helm/v3/pkg/chartutil"

	"go.lsp.dev/uri"
)

type ValuesFiles struct {
	MainValuesFile        *ValuesFile
	OverlayValuesFile     *ValuesFile
	AdditionalValuesFiles []*ValuesFile
}

func NewValuesFiles(rootURI uri.URI, mainValuesFileName string, lintOverlayValuesFile string, additionalValuesFilesGlob string, valuesFilePathHierarchy []string) *ValuesFiles {
	mainValuesFiles := getMainValuesFiles(rootURI, mainValuesFileName, valuesFilePathHierarchy)
	mainValuesFile := mainValuesFiles[0]

	excludedPaths := map[string]struct{}{}
	for _, valuesFile := range mainValuesFiles {
		excludedPaths[valuesFile.URI.Filename()] = struct{}{}
	}

	additionalValuesFiles := append([]*ValuesFile{}, mainValuesFiles[1:]...)
	additionalValuesFiles = append(additionalValuesFiles, getAdditionalValuesFiles(additionalValuesFilesGlob, rootURI, excludedPaths)...)

	overlayValuesFile := getLintOverlayValuesFile(lintOverlayValuesFile, additionalValuesFiles, rootURI)

	return &ValuesFiles{
		MainValuesFile:        mainValuesFile,
		OverlayValuesFile:     overlayValuesFile,
		AdditionalValuesFiles: additionalValuesFiles,
	}
}

func getMainValuesFiles(rootURI uri.URI, mainValuesFileName string, valuesFilePathHierarchy []string) []*ValuesFile {
	if len(valuesFilePathHierarchy) == 0 {
		return []*ValuesFile{NewValuesFileFromPath(filepath.Join(rootURI.Filename(), mainValuesFileName))}
	}

	result := []*ValuesFile{}
	for _, relativePath := range valuesFilePathHierarchy {
		candidate := filepath.Clean(filepath.Join(rootURI.Filename(), relativePath, mainValuesFileName))
		stat, err := os.Stat(candidate)
		if err != nil || stat.IsDir() {
			continue
		}
		result = append(result, NewValuesFileFromPath(candidate))
	}

	if len(result) == 0 {
		return []*ValuesFile{NewValuesFileFromPath(filepath.Join(rootURI.Filename(), mainValuesFileName))}
	}

	return result
}

func getLintOverlayValuesFile(lintOverlayValuesFile string, additionalValuesFiles []*ValuesFile, rootURI uri.URI) (overlayValuesFile *ValuesFile) {
	if lintOverlayValuesFile == "" && len(additionalValuesFiles) == 1 {
		overlayValuesFile = additionalValuesFiles[0]
	}
	if lintOverlayValuesFile != "" {
		for _, additionalValuesFile := range additionalValuesFiles {
			if filepath.Base(additionalValuesFile.URI.Filename()) == lintOverlayValuesFile {
				overlayValuesFile = additionalValuesFile
				break
			}
		}
		if overlayValuesFile == nil {
			overlayValuesFile = NewValuesFileFromPath(filepath.Join(rootURI.Filename(), lintOverlayValuesFile))
		}
	}
	return overlayValuesFile
}

func getAdditionalValuesFiles(additionalValuesFilesGlob string, rootURI uri.URI, excludedPaths map[string]struct{}) []*ValuesFile {
	additionalValuesFiles := []*ValuesFile{}
	if additionalValuesFilesGlob != "" {

		matches, err := filepath.Glob(filepath.Join(rootURI.Filename(), additionalValuesFilesGlob))
		if err != nil {
			logger.Error("Error loading additional values files with glob pattern", additionalValuesFilesGlob, err)
		} else {
			for _, match := range matches {
				if _, isExcluded := excludedPaths[match]; isExcluded {
					continue
				}
				additionalValuesFiles = append(additionalValuesFiles, NewValuesFileFromPath(match))
			}
		}
	}
	return additionalValuesFiles
}

func (v *ValuesFiles) AllValuesFiles() []*ValuesFile {
	// NOTE: we do not include the OverlayValuesFile because it values are not "real"
	return append([]*ValuesFile{v.MainValuesFile}, v.AdditionalValuesFiles...)
}

func (v *ValuesFiles) CoalescedValues() chartutil.Values {
	coalescedValues := chartutil.Values{}
	for _, valuesFile := range v.AllValuesFiles() {
		coalescedValues = chartutil.CoalesceTables(valuesFile.Values, coalescedValues)
	}
	return coalescedValues
}

func (v *ValuesFiles) GetPositionsForValue(query []string) []lsp.Location {
	logger.Debug(fmt.Sprintf("GetPositionsForValue with query %v", query))
	result := []lsp.Location{}
	for _, value := range v.AllValuesFiles() {
		queryCopy := slices.Clone(query)
		pos, err := util.GetPositionOfNode(&value.ValueNode, queryCopy)
		if err != nil {
			yaml, _ := value.Values.YAML()
			logger.Error(fmt.Sprintf("Error getting position for value in yaml file %s with query %v ", yaml, query), err)
			continue
		}
		end := pos
		if len(queryCopy) > 0 {
			end.Character += uint32(len(queryCopy[len(queryCopy)-1]))
		}
		result = append(result, lsp.Location{URI: value.URI, Range: lsp.Range{Start: pos, End: end}})
	}

	return result
}
