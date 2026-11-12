package metamodel

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Sources locates the three registry families the editor exposes. RegistryDir
// is the executable pattern registry; PresentationDir and InteractionDir hold
// the layout and interaction assets. Tests can inject temporary directories.
type Sources struct {
	RegistryDir     string
	PresentationDir string
	InteractionDir  string
}

// DefaultSources resolves the repository-relative asset families. A caller
// that only knows the pattern registry still gets the standard presentation
// and interaction families.
func DefaultSources(registryDir string) Sources {
	root := repositoryRoot()
	return Sources{
		RegistryDir:     registryDir,
		PresentationDir: filepath.Join(root, "patterns", "presentation"),
		InteractionDir:  filepath.Join(root, "patterns", "interaction"),
	}
}

// Asset is one machine-readable registry asset exposed to the editor. Data is
// the decoded YAML object so the UI can show every declared property without a
// second hand-written catalog. Executable is false when the asset family is
// declarative only; the compiler's Go closed set remains the authority.
type Asset struct {
	Name       string         `json:"name"`
	File       string         `json:"file"`
	Layer      string         `json:"layer,omitempty"`
	Category   string         `json:"category,omitempty"`
	Status     string         `json:"status,omitempty"`
	Executable bool           `json:"executable"`
	Data       map[string]any `json:"data,omitempty"`
}

func repositoryRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// loadAssets scans one directory for YAML assets. Missing directories are not
// fatal: a deployment may ship only the pattern registry. Files are returned in
// lexical order, so the exported JSON is deterministic.
func loadAssets(dir, layer string) []Asset {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Asset
	for _, entry := range entries {
		if entry.IsDir() || !isYAML(entry.Name()) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		data := map[string]any{}
		if err := yaml.Unmarshal(body, &data); err != nil {
			continue
		}
		name := assetName(data, entry.Name())
		out = append(out, Asset{
			Name:       name,
			File:       filepath.ToSlash(filepath.Join(filepath.Base(dir), entry.Name())),
			Layer:      firstStringValue(data["layer"], layer),
			Category:   firstStringValue(data["category"], ""),
			Status:     firstStringValue(data["status"], ""),
			Executable: false,
			Data:       data,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func isYAML(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".yaml" || ext == ".yml"
}

func assetName(data map[string]any, filename string) string {
	if metadata, ok := data["__metadata"].(map[string]any); ok {
		if name, ok := metadata["name"].(string); ok && name != "" {
			return name
		}
	}
	if name, ok := data["name"].(string); ok && name != "" {
		return name
	}
	return strings.TrimSuffix(filename, filepath.Ext(filename))
}

func firstStringValue(value any, fallback string) string {
	if text, ok := value.(string); ok && text != "" {
		return text
	}
	return fallback
}

// layoutAssets and interactAssets are the exported discovery seams. They are
// intentionally raw: a newly added declarative asset appears even before the
// runtime Go closed set learns its execution; the UI can mark it unavailable.
func layoutAssets(sources Sources) []Asset {
	return loadAssets(sources.PresentationDir, "presentation")
}

func interactAssets(sources Sources) []Asset {
	return loadAssets(sources.InteractionDir, "interaction")
}
