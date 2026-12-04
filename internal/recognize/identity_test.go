package recognize_test

import (
	"path/filepath"
	"testing"

	"agentsync/internal/recognize"
	"agentsync/internal/rules"
)

func TestFolderIdentityKnownNamesAndCustomOverrides(t *testing.T) {
	set := mustDefaults(t)
	root := t.TempDir()
	for _, profile := range set.Profiles {
		for _, name := range profile.Detect.FolderNames {
			dir := filepath.Join(root, name)
			mkdir(t, dir)
			// Even many generic markers for competing clients cannot steal identity.
			for _, file := range []string{"settings.json", "AGENTS.md", "CLAUDE.md", "GEMINI.md", "config.toml"} {
				writeFile(t, filepath.Join(dir, file), "{}")
			}
			mkdir(t, filepath.Join(dir, "skills"))
			if got, ok := set.DetectFolder(dir); !ok || got.ProfileID != profile.ID {
				t.Errorf("known identity %s = %+v/%v", name, got, ok)
			}
		}
	}
	configDir := useConfigDir(t)
	writeFile(t, filepath.Join(configDir, recognize.UserFileName), `{"version":1,"profiles":[
 {"id":"claude-code","label":"Work Claude","detect":{"folderNames":["claude-work"]},"placements":{"mcp":{"path":"work.json"}}},
 {"id":"marker-client","label":"Marker Client","detect":{"anyOf":[{"file":"client-identity.yaml"}]},"placements":{"skill":{"path":"custom/{name}"}}}
 ]}`)
	loaded, err := recognize.Load()
	if err != nil {
		t.Fatal(err)
	}
	named := filepath.Join(root, "claude-work")
	mkdir(t, named)
	if got, ok := loaded.DetectFolder(named); !ok || got.ProfileID != "claude-code" || got.Label != "Work Claude" {
		t.Errorf("named override = %+v/%v", got, ok)
	}
	src := recognize.SourceInfo{Kind: rules.KindMCP, BaseName: "servers.json"}
	if got := loaded.Suggest(src, "work-alias", named); !got.Detected || got.Location != "work-alias" || got.Path != "work.json" {
		t.Errorf("override placement = %+v", got)
	}
	markerOnly := filepath.Join(root, "arbitrary-custom-folder")
	writeFile(t, filepath.Join(markerOnly, "client-identity.yaml"), "identity: custom")
	if got, ok := loaded.DetectFolder(markerOnly); !ok || got.ProfileID != "marker-client" {
		t.Errorf("explicit marker-only custom profile = %+v/%v", got, ok)
	}
	if got, ok := loaded.DetectFolder(filepath.Join(root, ".claude")); ok {
		t.Errorf("whole-entry override retained old identity: %+v", got)
	}
}

func TestFolderIdentityAmbiguousBestScoreFailsSafe(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "custom")
	mkdir(t, dir)
	writeFile(t, filepath.Join(dir, "agent.yaml"), "identity: custom")
	first := recognize.Profile{ID: "first", Label: "First", Detect: recognize.Detect{FolderNames: []string{"custom"}}, Placements: map[string]recognize.PlacementSpec{rules.KindMCP: {Path: "first.json"}}}
	second := first
	second.ID, second.Label = "second", "Second"
	for _, profiles := range [][]recognize.Profile{{first, second}, {second, first}} {
		set := &recognize.Set{Profiles: profiles}
		if got, ok := set.DetectFolder(dir); ok || got != (recognize.FolderProfile{}) {
			t.Errorf("ambiguous identity must not depend on order: %+v/%v", got, ok)
		}
		src := recognize.SourceInfo{Kind: rules.KindMCP, BaseName: "servers.json"}
		if got := set.Suggest(src, "custom-alias", dir); got.Detected || got.Path != "servers.json" {
			t.Errorf("ambiguous placement = %+v", got)
		}
	}
	// Only the highest score must be unique; an earlier lower-scoring tie is irrelevant.
	strongest := first
	strongest.ID = "strongest"
	strongest.Detect.AnyOf = []recognize.DetectCondition{{File: "agent.yaml"}}
	set := &recognize.Set{Profiles: []recognize.Profile{first, second, strongest}}
	if got, ok := set.DetectFolder(dir); !ok || got.ProfileID != "strongest" {
		t.Errorf("unique highest score = %+v/%v", got, ok)
	}
	second.Disabled = true
	set.Profiles = []recognize.Profile{first, second}
	if got, ok := set.DetectFolder(dir); !ok || got.ProfileID != "first" {
		t.Errorf("disabled identity must not compete: %+v/%v", got, ok)
	}
}

func TestFolderIdentityRejectsGenericMarkersInScreenshotDirectories(t *testing.T) {
	// Existing saved defaults must be safe without migration or rewriting.
	useConfigDir(t)
	if _, err := recognize.WriteUserTemplate(); err != nil {
		t.Fatal(err)
	}
	set, err := recognize.Load()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, name := range []string{".arduinoIDE", ".pencil", ".openclaw", ".qwen", ".agent", ".config/waveterm", "unrelated-client"} {
		for _, marker := range []string{"settings.json", "skills", "AGENTS.md", "CLAUDE.md", "all"} {
			t.Run(name+"/"+marker, func(t *testing.T) {
				dir := filepath.Join(root, marker, filepath.FromSlash(name))
				mkdir(t, dir)
				if marker == "skills" || marker == "all" {
					mkdir(t, filepath.Join(dir, "skills"))
				}
				for _, file := range []string{"settings.json", "AGENTS.md", "CLAUDE.md"} {
					if marker == file || marker == "all" {
						writeFile(t, filepath.Join(dir, file), "{}")
					}
				}
				if got, ok := set.DetectFolder(dir); ok {
					t.Errorf("generic markers assigned unknown directory to %+v", got)
				}
				src := recognize.SourceInfo{Kind: rules.KindMCP, Name: "servers", BaseName: "servers.json"}
				got := set.Suggest(src, "unknown", dir)
				if got.Detected || got.ProfileID != "" || got.Location != "unknown" || got.Path != "servers.json" || got.Transform != nil {
					t.Errorf("unknown directory must keep generic placement, got %+v", got)
				}
			})
		}
	}
}
