package rbac

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The manifests in infra/applications are imported by hand into a running
// portal. Each must be accepted for the environment it names, so an
// administrator never finds a mistake only at import time.
func TestApplicationManifestsInInfraApplicationsParse(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "infra", "applications", "*", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no manifests found under infra/applications")
	}
	environment := regexp.MustCompile(`(?m)^  environment: ([a-z]+)$`)
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		match := environment.FindSubmatch(raw)
		if match == nil {
			t.Errorf("%s: no spec.environment", path)
			continue
		}
		if _, _, err := parseApplicationManifest(string(raw), string(match[1]), nil); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}

// CLIMS is reached only inside the portal, as a hosted module: every CLIMS
// manifest must register the module at /apps/extensions/clims, never an
// external launcher tile.
func TestCLIMSManifestsAreHostedModulesOnly(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "infra", "applications", "clims", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no CLIMS manifest found under infra/applications/clims")
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		manifest, input, err := parseApplicationManifest(string(raw), "production", nil)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if manifest.Metadata.ID != "clims" || manifest.Spec.Launch.Mode != "microfrontend" {
			t.Errorf("%s: id %q, launch mode %q; want clims as a microfrontend", path, manifest.Metadata.ID, manifest.Spec.Launch.Mode)
		}
		if input.IntegrationType != "hosted_module" || input.LaunchMode != "internal" || input.LaunchURL != "/apps/extensions/clims" {
			t.Errorf("%s: integration %q, launch mode %q, launch URL %q; want hosted_module, internal, /apps/extensions/clims",
				path, input.IntegrationType, input.LaunchMode, input.LaunchURL)
		}
	}
}
