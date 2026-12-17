package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDemoDeterministic(t *testing.T) {
	a, _ := json.Marshal(Demo())
	b, _ := json.Marshal(Demo())
	if string(a) != string(b) || Demo().Summary.Items != 8 {
		t.Fatal("demo not deterministic")
	}
}
func TestConnectionsFound(t *testing.T) {
	if Demo().Summary.Connections == 0 || len(Demo().Hubs) == 0 {
		t.Fatal("expected connections and hubs")
	}
}
func TestSharedInstrumentWeight(t *testing.T) {
	r, err := Explore(Input{Items: []Item{
		{Name: "A", Region: "R1", Instruments: []string{"viola"}, Themes: []string{"terra"}},
		{Name: "B", Region: "R2", Instruments: []string{"viola"}, Themes: []string{"mar"}},
	}})
	if err != nil || len(r.Connections) != 1 || r.Connections[0].Weight != 3 {
		t.Fatalf("unexpected %+v %v", r, err)
	}
}
func TestIsolatedDetected(t *testing.T) {
	r, _ := Explore(Input{Items: []Item{
		{Name: "A", Region: "R1", Instruments: []string{"viola"}},
		{Name: "B", Region: "R2", Instruments: []string{"tambor"}},
	}})
	if len(r.Isolated) != 2 {
		t.Fatalf("expected 2 isolated, got %v", r.Isolated)
	}
}
func TestEmptyRejected(t *testing.T) {
	if _, err := Explore(Input{}); err == nil {
		t.Fatal("empty should fail")
	}
}
func TestMissingNameRejected(t *testing.T) {
	if _, err := Explore(Input{Items: []Item{{Region: "R"}}}); err == nil {
		t.Fatal("missing name should fail")
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "<svg") {
		t.Fatal("chart")
	}
}
func TestPort(t *testing.T) {
	if Porta != 13280 {
		t.Fatal(Porta)
	}
}
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil || v["agente"] != "ara1328" {
		t.Fatalf("health %s", rec.Body.String())
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1328-lang"} {
		if !strings.Contains(Pagina, s) {
			t.Fatal(s)
		}
	}
}
func TestI18nEqualKeys(t *testing.T) {
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});let lang`).FindStringSubmatch(Pagina)
	if m == nil {
		t.Fatal("i18n not found")
	}
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dict); err != nil {
		t.Fatal(err)
	}
	keys := func(l string) []string {
		var k []string
		for key := range dict[l] {
			k = append(k, key)
		}
		sort.Strings(k)
		return k
	}
	if strings.Join(keys("pt"), ",") != strings.Join(keys("en"), ",") ||
		strings.Join(keys("es"), ",") != strings.Join(keys("en"), ",") {
		t.Fatal("i18n keys differ")
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(data), "README.pt-BR.md") ||
			!strings.Contains(string(data), "README.es.md") || !strings.Contains(string(data), "assets/demo.gif") {
			t.Fatal(f)
		}
	}
}
