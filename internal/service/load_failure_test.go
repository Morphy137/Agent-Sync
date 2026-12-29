package service_test

import (
	"os"
	"path/filepath"
	"testing"

	"agentsync/internal/apperr"
	"agentsync/internal/config"
	"agentsync/internal/service"
	"agentsync/internal/state"
)

const brokenJSON = `{"rootPath":"C:/x","locations":[{"alias":"claude","path":"C:/c"}],}`

func copiesOf(t *testing.T, path string) []string {
	t.Helper()
	matches, err := filepath.Glob(path + ".corrupt-*")
	if err != nil {
		t.Fatal(err)
	}
	return matches
}

func TestUnreadableFilesAreKeptBeforeAnySave(t *testing.T) {
	for name, code := range map[string]string{
		config.ConfigFileName: apperr.ConfigUnreadable,
		state.StateFileName:   apperr.StateUnreadable,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(config.ConfigEnvVar, dir)
			path := filepath.Join(dir, name)
			writeFile(t, path, brokenJSON)

			svc := service.New(nil)
			if got, _ := os.ReadFile(path); string(got) != brokenJSON {
				t.Fatal("starting changed the broken file")
			}
			if err := svc.LoadError(); !apperr.HasCode(err, code) {
				t.Fatalf("LoadError = %v", err)
			}
			if _, err := svc.SetTutorialCompleted(true); err != nil {
				t.Fatal(err)
			}
			if name == state.StateFileName {
				if err := state.NewState().Save(); err != nil {
					t.Fatal(err)
				}
			}
			copies := copiesOf(t, path)
			if len(copies) != 1 {
				t.Fatalf("copies = %v", copies)
			}
			if got, _ := os.ReadFile(copies[0]); string(got) != brokenJSON {
				t.Fatalf("copy = %q", got)
			}
			warnings := svc.LoadWarnings()
			if len(warnings) != 1 || warnings[0].Code != code || warnings[0].Path != path || warnings[0].Backup != copies[0] {
				t.Fatalf("warnings = %+v", warnings)
			}
			if err := svc.LoadError(); err != nil {
				t.Fatalf("a readable file must clear the error: %v", err)
			}
		})
	}
}

func TestMissingFilesAreANormalFirstRun(t *testing.T) {
	t.Setenv(config.ConfigEnvVar, t.TempDir())
	svc := service.New(nil)
	if err := svc.LoadError(); err != nil || len(svc.LoadWarnings()) != 0 {
		t.Fatalf("first run reported %v %v", err, svc.LoadWarnings())
	}
}

func TestRepairedConfigIsAdoptedInsteadOfDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(config.ConfigEnvVar, dir)
	path := filepath.Join(dir, config.ConfigFileName)
	writeFile(t, path, brokenJSON)
	svc := service.New(nil)
	writeFile(t, path, `{"version":1,"theme":"dark","language":"es"}`)
	cfg, err := svc.SetTutorialCompleted(true)
	if err != nil || cfg.Theme != "dark" {
		t.Fatalf("repaired settings lost: %+v %v", cfg, err)
	}
}

func TestConfigBrokenWhileRunningKeepsCopyAndWarns(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(config.ConfigEnvVar, dir)
	path := filepath.Join(dir, config.ConfigFileName)
	var events []string
	svc := service.New(func(name string, _ any) { events = append(events, name) })
	if _, err := svc.SetTutorialCompleted(true); err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, brokenJSON)
	if err := svc.LoadError(); !apperr.HasCode(err, apperr.ConfigUnreadable) {
		t.Fatalf("LoadError = %v", err)
	}
	if err := svc.SetStartWithWindows(true); err != nil {
		t.Fatal(err)
	}
	cfg, err := svc.GetConfig()
	if err != nil || !cfg.TutorialCompleted {
		t.Fatalf("settings in memory lost: %+v %v", cfg, err)
	}
	if len(copiesOf(t, path)) != 1 {
		t.Fatal("broken file not kept")
	}
	warned := 0
	for _, e := range events {
		if e == service.LoadWarningEvent {
			warned++
		}
	}
	if warned != 1 {
		t.Fatalf("warning emitted %d times", warned)
	}
}
