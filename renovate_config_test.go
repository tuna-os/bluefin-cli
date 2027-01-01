package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// The hosted Renovate app runs no command it has not allowlisted: a
// postUpgradeTasks block tidies nothing and fails the artifact update of every
// dependency PR (#664, #698). postUpdateOptions is the supported way to tidy.
func TestRenovateConfigTidiesWithoutPostUpgradeTasks(t *testing.T) {
	data, err := os.ReadFile("renovate.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		PostUpdateOptions []string                     `json:"postUpdateOptions"`
		PostUpgradeTasks  json.RawMessage              `json:"postUpgradeTasks"`
		PackageRules      []map[string]json.RawMessage `json:"packageRules"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if config.PostUpgradeTasks != nil {
		t.Error("renovate.json sets postUpgradeTasks, which the hosted Renovate app rejects")
	}
	for i, rule := range config.PackageRules {
		if _, ok := rule["postUpgradeTasks"]; ok {
			t.Errorf("packageRules[%d] sets postUpgradeTasks, which the hosted Renovate app rejects", i)
		}
	}
	if !slices.Contains(config.PostUpdateOptions, "gomodTidy") {
		t.Error("renovate.json must keep the gomodTidy postUpdateOption")
	}
}
