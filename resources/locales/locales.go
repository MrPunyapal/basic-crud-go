// Package locales provides the Basic CRUD interface labels for server-rendered views.
package locales

import (
	_ "embed"
	"encoding/json"
	"maps"
)

//go:embed labels.json
var data []byte

var catalog = loadLabels()

func loadLabels() map[string]map[string]string {
	var labels map[string]map[string]string
	if err := json.Unmarshal(data, &labels); err != nil {
		panic("load embedded interface labels: " + err.Error())
	}
	return labels
}

// Labels supplies a copy of the locale's display labels, with English fallback.
func Labels(locale string) map[string]string {
	labels := maps.Clone(catalog["en"])
	maps.Copy(labels, catalog[locale])
	return labels
}
