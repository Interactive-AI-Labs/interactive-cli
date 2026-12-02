package platform

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/google/go-querystring/query"
)

func floatPtr(f float64) *float64 { return &f }

func intPtr(i int) *int { return &i }

// readRouterModelFixture reads a response captured from the platform.
func readRouterModelFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "router_models", name))
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	return data
}

func TestRouterModelListOptionsQuery(t *testing.T) {
	tests := []struct {
		name string
		opts RouterModelListOptions
		want string
	}{
		{
			name: "unset modalities send no key",
			opts: RouterModelListOptions{Limit: 10, Region: "eu"},
			want: "limit=10&region=eu",
		},
		{
			name: "each modality is sent under its own key",
			opts: RouterModelListOptions{Limit: 10, InputModality: "audio", OutputModality: "text"},
			want: "inputModality=audio&limit=10&outputModality=text",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, err := query.Values(tt.opts)
			if err != nil {
				t.Fatalf("query.Values() error = %v", err)
			}
			if got := q.Encode(); got != tt.want {
				t.Errorf("query = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeRouterModelList(t *testing.T) {
	tests := []struct {
		name      string
		body      []byte
		opts      RouterModelListOptions
		wantErr   string
		wantMeta  PageMeta
		wantCount int
		rowIndex  int
		wantRow   ModelRow
	}{
		{
			name:      "first row: name, id, developer, provider names and modalities",
			body:      readRouterModelFixture(t, "list_dev.json"),
			opts:      RouterModelListOptions{Limit: 5},
			wantMeta:  PageMeta{Page: 1, Limit: 5, TotalItems: 117, TotalPages: 24},
			wantCount: 5,
			wantRow: ModelRow{
				ModelName:        "interactive/agent",
				ID:               "9c0c68fa-cf46-55f1-bd4b-d67650945e83",
				Developer:        "interactiveAI",
				ContextLength:    intPtr(1048576),
				InputModalities:  []string{"audio", "file", "image", "text", "video"},
				OutputModalities: []string{"text"},
				Region:           "us",
				Recommendations:  map[string]int{},
				ProviderNames:    []string{"Google", "Google AI Studio"},
			},
		},
		{
			name:      "recommendation ranks per category",
			body:      readRouterModelFixture(t, "list_dev.json"),
			opts:      RouterModelListOptions{Page: 1, Limit: 5},
			wantMeta:  PageMeta{Page: 2, Limit: 5, TotalItems: 117, TotalPages: 24},
			wantCount: 5,
			rowIndex:  4,
			wantRow: ModelRow{
				ModelName:        "interactive/anthropic/claude-haiku-4.5",
				ID:               "792920fc-6730-5b2e-a8cd-dc0c08dd7ada",
				Developer:        "anthropic",
				ContextLength:    intPtr(200000),
				InputModalities:  []string{"file", "image", "text"},
				OutputModalities: []string{"text"},
				Region:           "us",
				Recommendations:  map[string]int{"chat": 7, "vision": 6},
				ProviderNames:    []string{"Amazon Bedrock", "Anthropic", "Azure", "Google"},
			},
		},
		{
			name:      "null provider names, context and modalities stay nil; no limit gives no page count",
			body:      readRouterModelFixture(t, "list_eu_no_provider_names_dev.json"),
			wantMeta:  PageMeta{Page: 1, TotalItems: 2},
			wantCount: 2,
			wantRow: ModelRow{
				ModelName:       "interactive/google/gemini-2.5-flash",
				ID:              "7af16164-ff52-5b3f-99a8-3f979368ba9e",
				Developer:       "google",
				Region:          "eu",
				Recommendations: map[string]int{},
			},
		},
		{
			name:     "page past the end reports the 1-indexed page and total_count",
			body:     []byte(`{"object":"list","total_count":7,"data":[]}`),
			opts:     RouterModelListOptions{Page: 2, Limit: 5},
			wantMeta: PageMeta{Page: 3, Limit: 5, TotalItems: 7, TotalPages: 2},
		},
		{
			// Shape of platform v1.51.52 public.py::list_models, which predates total_count.
			name:    "a platform without total_count is not supported",
			body:    []byte(`{"object":"list","data":[{"id":"x"}]}`),
			wantErr: "this platform does not support 'iai router models list' yet",
		},
		{
			name:    "missing data is an error",
			body:    []byte(`{"object":"list","total_count":0}`),
			wantErr: "failed to decode list router models response: no data in the response",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, meta, raw, err := decodeRouterModelList(tt.body, tt.opts)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				if rows != nil || raw != nil {
					t.Errorf("got %d rows and raw %.40s with an error", len(rows), raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("decodeRouterModelList() error = %v", err)
			}
			if len(rows) != tt.wantCount {
				t.Fatalf("len(rows) = %d, want %d", len(rows), tt.wantCount)
			}
			if meta != tt.wantMeta {
				t.Errorf("meta = %#v, want %#v", meta, tt.wantMeta)
			}
			if len(rows) > 0 && !reflect.DeepEqual(rows[tt.rowIndex], tt.wantRow) {
				t.Errorf("row %d = %#v, want %#v", tt.rowIndex, rows[tt.rowIndex], tt.wantRow)
			}
			if !bytes.Equal(raw, tt.body) {
				t.Errorf("raw = %.40s, want the body as received", raw)
			}
		})
	}
}

// The ID column must be the id by-id takes.
func TestModelRowIDIsByIDID(t *testing.T) {
	rows, _, _, err := decodeRouterModelList(
		readRouterModelFixture(t, "list_dev.json"),
		RouterModelListOptions{},
	)
	if err != nil {
		t.Fatalf("decodeRouterModelList() error = %v", err)
	}
	var detail RouterModelDetail
	if err := json.Unmarshal(readRouterModelFixture(t, "by_id_haiku_dev.json"), &detail); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	i := slices.IndexFunc(rows, func(r ModelRow) bool { return r.ModelName == detail.ModelName })
	if i < 0 {
		t.Fatalf("%s not in the list body", detail.ModelName)
	}
	if rows[i].ID != detail.ID {
		t.Errorf("row ID = %q, by-id ID = %q", rows[i].ID, detail.ID)
	}
}

func TestRouterModelDetailUnmarshal(t *testing.T) {
	read := func(name string) []byte { return readRouterModelFixture(t, name) }
	withField := func(payload []byte, key, value string) []byte {
		t.Helper()
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(payload, &fields); err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}
		fields[key] = json.RawMessage(value)
		edited, err := json.Marshal(fields)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		return edited
	}

	type decoded struct {
		Developer     string
		Providers     int
		FirstProvider *RouterModelProvider
	}
	azure, anthropic := "azure", "anthropic"
	firstProvider := func(uptime *float64) *RouterModelProvider {
		return &RouterModelProvider{
			Name: "Azure",
			Tag:  &azure,
			Prices: map[string]float64{
				"input":                1e-7,
				"output":               5e-7,
				"input_cache_read":     1e-8,
				"input_cache_creation": 1.25e-7,
				"output_reasoning":     5e-7,
			},
			ContextLength:   intPtr(1050000),
			MaxOutputTokens: intPtr(128000),
			UptimeLastDay:   uptime,
		}
	}
	tests := []struct {
		name    string
		payload []byte
		want    decoded
	}{
		{
			name:    "backend with developer and uptime",
			payload: read("by_id.json"),
			want: decoded{
				Developer:     "openai",
				Providers:     6,
				FirstProvider: firstProvider(floatPtr(92.01388888888889)),
			},
		},
		{
			name:    "developer is read from its own field",
			payload: withField(read("by_id.json"), "developer", `"OpenAI"`),
			want: decoded{
				Developer:     "OpenAI",
				Providers:     6,
				FirstProvider: firstProvider(floatPtr(92.01388888888889)),
			},
		},
		{
			name:    "provider latency and throughput percentiles",
			payload: read("by_id_sonnet_dev.json"),
			want: decoded{
				Developer: "anthropic",
				Providers: 4,
				FirstProvider: &RouterModelProvider{
					Name: "Anthropic",
					Tag:  &anthropic,
					Prices: map[string]float64{
						"input":                3e-6,
						"output":               0.000015,
						"input_cache_read":     3e-7,
						"input_cache_creation": 3.75e-6,
						"output_reasoning":     0.000015,
					},
					ContextLength:     intPtr(1000000),
					MaxOutputTokens:   intPtr(64000),
					UptimeLastDay:     floatPtr(100),
					LatencyLast30m:    &RouterModelPercentiles{P50: floatPtr(1028)},
					ThroughputLast30m: &RouterModelPercentiles{P50: floatPtr(46)},
				},
			},
		},
		{
			name:    "null providers decode to none",
			payload: withField(read("by_id.json"), "providers", "null"),
			want:    decoded{Developer: "openai"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var detail RouterModelDetail
			if err := json.Unmarshal(tt.payload, &detail); err != nil {
				t.Fatalf("json.Unmarshal() error = %v", err)
			}
			got := decoded{
				Developer: detail.Developer,
				Providers: len(detail.Providers),
			}
			if len(detail.Providers) > 0 {
				got.FirstProvider = &detail.Providers[0]
			}
			if !reflect.DeepEqual(got, tt.want) {
				gotJSON, _ := json.Marshal(got)
				wantJSON, _ := json.Marshal(tt.want)
				t.Errorf("decoded = %s\nwant      %s", gotJSON, wantJSON)
			}
		})
	}
}
