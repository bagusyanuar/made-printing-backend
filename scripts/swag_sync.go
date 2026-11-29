package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	modulesDir = "internal/modules"
	docsAPIDir = "docs/api"
)

func main() {
	bumpMod := flag.String("bump", "", "Module name to manually bump (e.g. auth, user)")
	bumpType := flag.String("type", "patch", "Semver bump type: patch, minor, or major")
	flag.Parse()

	if *bumpMod != "" {
		if err := manualBump(*bumpMod, *bumpType); err != nil {
			fmt.Fprintf(os.Stderr, "swag_sync: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := syncAll(); err != nil {
		fmt.Fprintf(os.Stderr, "swag_sync: %v\n", err)
		os.Exit(1)
	}
}

func syncAll() error {
	modules, err := listModules()
	if err != nil {
		return err
	}

	if err := cleanStaleDocs(modules); err != nil {
		return err
	}

	for _, mod := range modules {
		if err := syncModule(mod, true); err != nil {
			return fmt.Errorf("module %s: %w", mod, err)
		}
	}
	return nil
}

func manualBump(mod, kind string) error {
	modPath := filepath.Join(modulesDir, mod)
	info, err := os.Stat(modPath)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("module %q does not exist in %s", mod, modulesDir)
	}

	ver, err := readOrInitVersion(mod)
	if err != nil {
		return err
	}

	nextVer, err := bumpSemver(ver, kind)
	if err != nil {
		return err
	}

	if err := writeVersion(mod, nextVer); err != nil {
		return err
	}
	fmt.Printf("[%s] version bumped (%s): %s -> %s\n", mod, kind, ver, nextVer)

	return syncModule(mod, false)
}

func syncModule(mod string, autoBump bool) error {
	ver, err := readOrInitVersion(mod)
	if err != nil {
		return err
	}

	outDir := filepath.Join(docsAPIDir, mod)
	jsonPath := filepath.Join(outDir, mod+"_swagger.json")
	yamlPath := filepath.Join(outDir, mod+"_swagger.yaml")

	oldCanonical, hadOldSpec := readCanonicalSpec(jsonPath)

	cmd := exec.Command(
		"swag", "init",
		"-g", "main.go",
		"-d", fmt.Sprintf("cmd/api,%s", filepath.Join(modulesDir, mod)),
		"--instanceName", mod,
		"-o", outDir,
		"--outputTypes", "json,yaml",
		"--parseDependency",
		"--parseInternal",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("swag init failed: %w", err)
	}

	newCanonical, ok := readCanonicalSpec(jsonPath)
	if !ok {
		return fmt.Errorf("generated spec missing or invalid JSON at %s", jsonPath)
	}

	if autoBump && hadOldSpec && !bytes.Equal(oldCanonical, newCanonical) {
		nextVer, err := bumpSemver(ver, "patch")
		if err != nil {
			return err
		}
		if err := writeVersion(mod, nextVer); err != nil {
			return err
		}
		fmt.Printf("[%s] spec changed -> auto-bumped version: %s -> %s\n", mod, ver, nextVer)
		ver = nextVer
	}

	if err := injectJSONVersion(jsonPath, ver); err != nil {
		return err
	}
	if err := injectYAMLVersion(yamlPath, ver); err != nil {
		return err
	}

	fmt.Printf("[%s] OpenAPI spec synced (v%s)\n", mod, ver)
	return nil
}

func listModules() ([]string, error) {
	entries, err := os.ReadDir(modulesDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", modulesDir, err)
	}
	var mods []string
	for _, entry := range entries {
		if entry.IsDir() {
			mods = append(mods, entry.Name())
		}
	}
	sort.Strings(mods)
	return mods, nil
}

func cleanStaleDocs(activeModules []string) error {
	active := make(map[string]struct{}, len(activeModules))
	for _, m := range activeModules {
		active[m] = struct{}{}
	}

	entries, err := os.ReadDir(docsAPIDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, ok := active[entry.Name()]; !ok {
			if err := os.RemoveAll(filepath.Join(docsAPIDir, entry.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func readOrInitVersion(mod string) (string, error) {
	verPath := filepath.Join(modulesDir, mod, "VERSION")
	data, err := os.ReadFile(verPath)
	if err != nil {
		if os.IsNotExist(err) {
			if writeErr := writeVersion(mod, "1.0.0"); writeErr != nil {
				return "", writeErr
			}
			return "1.0.0", nil
		}
		return "", err
	}
	ver := strings.TrimSpace(string(data))
	if ver == "" {
		ver = "1.0.0"
		if err := writeVersion(mod, ver); err != nil {
			return "", err
		}
	}
	return ver, nil
}

func writeVersion(mod, ver string) error {
	verPath := filepath.Join(modulesDir, mod, "VERSION")
	return os.WriteFile(verPath, []byte(ver+"\n"), 0o644)
}

func bumpSemver(ver, kind string) (string, error) {
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(ver), "v"), ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid semver %q (expected X.Y.Z)", ver)
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", fmt.Errorf("invalid major version in %q: %w", ver, err)
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("invalid minor version in %q: %w", ver, err)
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return "", fmt.Errorf("invalid patch version in %q: %w", ver, err)
	}

	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "patch":
		patch++
	case "minor":
		minor++
		patch = 0
	case "major":
		major++
		minor = 0
		patch = 0
	default:
		return "", fmt.Errorf("invalid bump type %q (must be patch, minor, or major)", kind)
	}

	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
}

// readCanonicalSpec normalizes the OpenAPI JSON while stripping info.version
// so version-only updates do not trigger a false-positive spec diff.
func readCanonicalSpec(jsonPath string) ([]byte, bool) {
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, false
	}

	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, false
	}

	if info, ok := doc["info"].(map[string]any); ok {
		delete(info, "version")
	}

	canonical, err := json.Marshal(doc)
	if err != nil {
		return nil, false
	}
	return canonical, true
}

func injectJSONVersion(jsonPath, ver string) error {
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return err
	}

	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}

	info, ok := doc["info"].(map[string]any)
	if !ok {
		info = make(map[string]any)
		doc["info"] = info
	}
	info["version"] = ver

	out, err := json.MarshalIndent(doc, "", "    ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	return os.WriteFile(jsonPath, out, 0o644)
}

func injectYAMLVersion(yamlPath, ver string) error {
	raw, err := os.ReadFile(yamlPath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(raw), "\n")
	inInfo := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			inInfo = trimmed == "info:"
			continue
		}
		if inInfo && strings.HasPrefix(trimmed, "version:") {
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			lines[i] = fmt.Sprintf("%sversion: %q", indent, ver)
			break
		}
	}

	return os.WriteFile(yamlPath, []byte(strings.Join(lines, "\n")), 0o644)
}
