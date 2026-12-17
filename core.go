// core.go — connection graph core of ARA 1328 (pure, testable, stdlib only).
package main

import (
	"errors"
	"sort"
	"strings"
)

type Item struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Region      string   `json:"region"`
	Instruments []string `json:"instruments"`
	Themes      []string `json:"themes"`
}
type Input struct {
	Items []Item `json:"items"`
}
type Summary struct {
	Items       int     `json:"items"`
	Connections int     `json:"connections"`
	Hubs        int     `json:"hubs"`
	Isolated    int     `json:"isolated"`
	Regions     int     `json:"regions"`
	AvgDegree   float64 `json:"avgDegree"`
}
type Highlight struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Score  float64 `json:"score"`
}
type Connection struct {
	A       string   `json:"a"`
	B       string   `json:"b"`
	Weight  int      `json:"weight"`
	Shared  []string `json:"shared"`
	Reasons []string `json:"reasons"`
}
type Result struct {
	Agente        string         `json:"agente"`
	ReferenceDate string         `json:"referenceDate"`
	Summary       Summary        `json:"summary"`
	Items         []Highlight    `json:"items"`
	Connections   []Connection   `json:"connections"`
	Hubs          []string       `json:"hubs"`
	Isolated      []string       `json:"isolated"`
	Regions       map[string]int `json:"regions"`
	Input         Input          `json:"input"`
}

func shared(a, b []string) []string {
	set := map[string]bool{}
	for _, x := range a {
		set[strings.ToLower(x)] = true
	}
	var out []string
	for _, y := range b {
		if set[strings.ToLower(y)] {
			out = append(out, y)
		}
	}
	sort.Strings(out)
	return out
}

func Explore(input Input) (Result, error) {
	if len(input.Items) == 0 {
		return Result{}, errors.New("provide a non-empty items array")
	}
	for i, it := range input.Items {
		if strings.TrimSpace(it.Name) == "" || strings.TrimSpace(it.Region) == "" {
			return Result{}, errors.New("item needs name and region")
		}
		_ = i
	}
	degree := map[string]int{}
	regions := map[string]int{}
	for _, it := range input.Items {
		regions[it.Region]++
		degree[it.Name] = 0
	}
	var conns []Connection
	for i := 0; i < len(input.Items); i++ {
		for j := i + 1; j < len(input.Items); j++ {
			a, b := input.Items[i], input.Items[j]
			inst := shared(a.Instruments, b.Instruments)
			themes := shared(a.Themes, b.Themes)
			weight := len(inst)*3 + len(themes)*2
			var reasons []string
			if len(inst) > 0 {
				reasons = append(reasons, "instrument")
			}
			if len(themes) > 0 {
				reasons = append(reasons, "theme")
			}
			if a.Region == b.Region {
				weight++
				reasons = append(reasons, "region")
			}
			if weight == 0 {
				continue
			}
			degree[a.Name] += weight
			degree[b.Name] += weight
			conns = append(conns, Connection{A: a.Name, B: b.Name, Weight: weight,
				Shared: append(inst, themes...), Reasons: reasons})
		}
	}
	sort.Slice(conns, func(i, j int) bool {
		if conns[i].Weight != conns[j].Weight {
			return conns[i].Weight > conns[j].Weight
		}
		return conns[i].A+conns[i].B < conns[j].A+conns[j].B
	})
	if conns == nil {
		conns = []Connection{}
	}
	maxDeg := 1
	for _, d := range degree {
		if d > maxDeg {
			maxDeg = d
		}
	}
	type ranked struct {
		item Item
		deg  int
	}
	var order []ranked
	var isolated []string
	totalDeg := 0
	for _, it := range input.Items {
		order = append(order, ranked{it, degree[it.Name]})
		totalDeg += degree[it.Name]
		if degree[it.Name] == 0 {
			isolated = append(isolated, it.Name)
		}
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].deg != order[j].deg {
			return order[i].deg > order[j].deg
		}
		return order[i].item.Name < order[j].item.Name
	})
	var highlights []Highlight
	var hubs []string
	for _, r := range order {
		score := float64(int(float64(r.deg)/float64(maxDeg)*1000)) / 10
		highlights = append(highlights, Highlight{Name: r.item.Name,
			Detail: r.item.Type + " · " + r.item.Region + " · " + strings.Join(r.item.Instruments, ", "),
			Score:  score})
		if r.deg >= maxDeg/2 && r.deg > 0 {
			hubs = append(hubs, r.item.Name)
		}
	}
	if isolated == nil {
		isolated = []string{}
	}
	if hubs == nil {
		hubs = []string{}
	}
	avg := float64(int(float64(totalDeg)/float64(len(input.Items))*10)) / 10
	return Result{Agente: "ara1328", ReferenceDate: "2026-12-17",
		Summary: Summary{Items: len(input.Items), Connections: len(conns), Hubs: len(hubs),
			Isolated: len(isolated), Regions: len(regions), AvgDegree: avg},
		Items: highlights, Connections: conns, Hubs: hubs, Isolated: isolated,
		Regions: regions, Input: input}, nil
}

var DemoInput = Input{Items: []Item{
	{Name: "Maracatu da Aurora", Type: "performance", Region: "Recife", Instruments: []string{"alfaia", "gonguê", "caixa"}, Themes: []string{"carnaval", "ancestralidade"}},
	{Name: "Congada do Rosário", Type: "festa", Region: "Minas Gerais", Instruments: []string{"caixa", "cuíca", "viola"}, Themes: []string{"fé", "ancestralidade"}},
	{Name: "Moda de Viola do Sertão", Type: "canção", Region: "Sertão", Instruments: []string{"viola"}, Themes: []string{"terra", "saudade"}},
	{Name: "Fandango Caiçara", Type: "dança", Region: "Paraná", Instruments: []string{"viola", "rabeca", "adufo"}, Themes: []string{"mar", "festa"}},
	{Name: "Carimbó do Rio", Type: "dança", Region: "Pará", Instruments: []string{"curimbó", "maracas"}, Themes: []string{"rio", "festa"}},
	{Name: "Coco de Roda Antigo", Type: "dança", Region: "Paraíba", Instruments: []string{"pandeiro", "ganzá"}, Themes: []string{"terra", "festa"}},
	{Name: "Xote da Feira", Type: "canção", Region: "Caruaru", Instruments: []string{"sanfona", "triângulo", "zabumba"}, Themes: []string{"feira", "festa"}},
	{Name: "Modinha da Varanda", Type: "canção", Region: "Goiás", Instruments: []string{"viola", "flauta"}, Themes: []string{"saudade", "amor"}},
}}

func Demo() Result {
	r, _ := Explore(DemoInput)
	return r
}
