package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

func TestPrintReportWidgetData(t *testing.T) {
	const tokens = `"metrics":[{"measure":"totalTokens","aggregation":"sum"}]`
	tests := []struct {
		name   string
		widget string
		data   string
		agents bool
		want   string
	}{
		{
			name:   "breakdown with none, others and labels",
			widget: `{"dimensions":[{"field":"agent"}],` + tokens + `}`,
			data: `{"fully_priced":true,"others_count":3,"labels":{"a-1":"Support"},"rows":[
				{"agent":"a-1","sum_totalTokens":12345678901234567},{"agent":"__none__","sum_totalTokens":2},
				{"agent":null,"sum_totalTokens":null},{"agent":"__others__","sum_totalTokens":1}],
				"totals":{"sum_totalTokens":12345678901234570}}`,
			want: `AGENT        SUM TOTAL TOKENS
Support      12345678901234567
(none)       2
(none)       -
others (3)   1
Total        12345678901234570
`,
		},
		{
			name: "others that can't be added up",
			widget: `{"dimensions":[{"field":"agent"}],"metrics":[
				{"measure":"latency","aggregation":"avg"}]}`,
			data: `{"fully_priced":true,"others_count":3,"rows":[{"agent":"a-1","avg_latency":2}],
				"totals":{"avg_latency":5}}`,
			want: "AGENT   AVG LATENCY\na-1     2\nTotal   5\n\nGroups not listed: 3\n",
		},
		{
			name: "metrics keep the widget's order",
			widget: `{"dimensions":[{"field":"model"}],"metrics":[
				{"measure":"totalCost","aggregation":"sum"},{"measure":"count","aggregation":"count"}]}`,
			data: `{"fully_priced":true,"currency":"USD","rows":[
				{"count_count":2,"extra":"x","model":"m","sum_totalCost":0.30000000000000004}],
				"totals":{"count_count":2,"sum_totalCost":0.30000000000000004}}`,
			want: `MODEL   SUM TOTAL COST (USD)   COUNT   EXTRA
m       0.3                    2       x
Total   0.3                    2       
`,
		},
		{
			name:   "days are UTC dates",
			widget: `{"dimensions":[{"field":"model"}],` + tokens + `}`,
			data: `{"fully_priced":true,"granularity":"day","rows":[
				{"model":"m","sum_totalTokens":5,"time_dimension":"2026-12-21T00:00:00Z"}],
				"totals":{"sum_totalTokens":5}}`,
			want: `TIME             MODEL   SUM TOTAL TOKENS
2026-12-21 UTC   m       5
Total                    5
`,
		},
		{
			name:   "hours are local",
			widget: `{` + tokens + `}`,
			data: `{"fully_priced":true,"granularity":"hour","rows":[
				{"sum_totalTokens":5,"time_dimension":"2026-12-21T09:00:00Z"}],"totals":{}}`,
			want: "TIME                      SUM TOTAL TOKENS\n" +
				LocalTime("2026-12-21T09:00:00Z") + "   5\n",
		},
		{
			name:   "one number, no total",
			widget: `{` + tokens + `}`,
			data:   `{"fully_priced":true,"rows":[{"sum_totalTokens":0}],"totals":{"sum_totalTokens":0}}`,
			want:   "SUM TOTAL TOKENS\n0\n",
		},
		{
			name:   "rows in different units, no total",
			widget: `{"dimensions":[{"field":"resource"}],"metrics":[{"measure":"minutes","aggregation":"sum"}]}`,
			data: `{"fully_priced":true,"row_units":{"ram":{"sum_minutes":"gb_minutes"}},"rows":[
				{"resource":"ram","sum_minutes":10.5},{"resource":"vcpu","sum_minutes":7}],
				"totals":{"sum_minutes":7}}`,
			want: "RESOURCE   SUM MINUTES\nram        10.5 gb minutes\nvcpu       7\n",
		},
		{
			name:   "one unit for the metric",
			widget: `{"metrics":[{"measure":"minutes","aggregation":"sum"}]}`,
			data:   `{"fully_priced":true,"units":{"sum_minutes":"gb_minutes"},"rows":[{"sum_minutes":10}]}`,
			want:   "SUM MINUTES\n10 gb minutes\n",
		},
		{
			name:   "outcome split, no total",
			widget: `{"ratio":true,"dimensions":[{"field":"outcome"}]}`,
			data: `{"fully_priced":true,"labels":{"part":"Failed","rest":"Succeeded"},"rows":[
				{"outcome":"part","ratio":0.25},{"outcome":"rest","ratio":0.75}],"totals":{"ratio":0.25}}`,
			want: "OUTCOME     RATIO\nFailed      0.25\nSucceeded   0.75\n",
		},
		{
			name:   "status",
			widget: `{"metrics":[{"measure":"status","aggregation":"state"}]}`,
			data: `{"fully_priced":true,"segments":[{"state":"stopped"}],"totals":{},
				"rows":[{"state_status":"running","workload":"api"}]}`,
			want: "WORKLOAD   STATE STATUS\napi        running\n\n" +
				"This is the latest state; --json lists every change in the range.\n",
		},
		{
			name:   "estimated and unpriced cost",
			widget: `{}`,
			data:   `{"estimate":true,"currency":"USD","rows":[{"sum_totalCost":1.5}]}`,
			want: "SUM TOTAL COST (USD)\n1.5\n\nToday's cost is an estimate.\n\n" +
				"Some usage has no price yet, so the cost is incomplete.\n",
		},
		{
			name:   "billing cost has its currency",
			widget: `{"metrics":[{"measure":"cost","aggregation":"sum"}]}`,
			data:   `{"fully_priced":true,"currency":"USD","rows":[{"sum_cost":1.5}]}`,
			want:   "SUM COST (USD)\n1.5\n",
		},
		{name: "no rows", widget: `{}`, data: `{"rows":[]}`, want: "No data in this range.\n"},
		{
			name: "no rows for the agents", widget: `{}`, data: `{"rows":[]}`, agents: true,
			want: "No data in this range.\nCheck the --agents names with 'iai agents list'.\n",
		},
		{
			name: "not recorded yet", widget: `{}`, data: `{"unavailable_reason":"no_data_yet"}`,
			want: "Data for this range has not been recorded yet.\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := PrintReportWidgetData(
				&out,
				decode[map[string]any](t, tt.widget),
				decode[platform.ReportWidgetData](t, tt.data),
				tt.agents,
			)
			if err != nil || out.String() != tt.want {
				t.Errorf("err %v, got\n%s\nwant\n%s", err, out.String(), tt.want)
			}
		})
	}
}

func TestReportWidgetColumns(t *testing.T) {
	tests := []struct {
		name, widget, rows, want, breakdown string
	}{
		{
			name: "time, breakdown, metrics in order, then the rest by name",
			widget: `{"dimensions":[{"field":"model"}],"metrics":[
				{"measure":"totalCost","aggregation":"sum"},{"measure":"count","aggregation":"count"}]}`,
			rows: `[{"z":1,"count_count":1,"model":"m"},
				{"a":1,"sum_totalCost":1,"time_dimension":"2026-12-21"}]`,
			want:      "time_dimension model sum_totalCost count_count a z",
			breakdown: "model",
		},
		{
			name:      "no breakdown",
			widget:    `{"metrics":[{"measure":"status","aggregation":"state"}]}`,
			rows:      `[{"state_status":"running","workload":"api"}]`,
			want:      "workload state_status",
			breakdown: "workload",
		},
		{
			name:      "malformed lists",
			widget:    `{"dimensions":"model","metrics":[1]}`,
			rows:      `[{"b":1,"a":1}]`,
			want:      "a b",
			breakdown: "workload",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			columns, breakdown := reportWidgetColumns(
				decode[map[string]any](t, tt.widget), decode[[]map[string]any](t, tt.rows),
			)
			if got := strings.Join(columns, " "); got != tt.want || breakdown != tt.breakdown {
				t.Errorf("got %q by %q, want %q by %q", got, breakdown, tt.want, tt.breakdown)
			}
		})
	}
}

func TestReportColumnHeader(t *testing.T) {
	tests := []struct{ col, currency, want string }{
		{"time_dimension", "USD", "TIME"},
		{"count_count", "", "COUNT"},
		{"sum_totalTokens", "USD", "SUM TOTAL TOKENS"},
		{"sum_totalCost", "USD", "SUM TOTAL COST (USD)"},
		{"sum_cost", "USD", "SUM COST (USD)"},
		{"sum_cost", "", "SUM COST"},
		{"model\x1b", "", "MODEL\ufffd"},
	}
	for _, tt := range tests {
		if got := reportColumnHeader(tt.col, tt.currency); got != tt.want {
			t.Errorf("%q in %q: got %q, want %q", tt.col, tt.currency, got, tt.want)
		}
	}
}

func TestReportFigure(t *testing.T) {
	tests := []struct {
		value any
		unit  string
		want  string
	}{
		{nil, "gb_minutes", "-"},
		{"running", "gb_minutes", "running"},
		{json.Number("0"), "", "0"},
		{json.Number("12345678901234567"), "", "12345678901234567"},
		{json.Number("0.30000000000000004"), "", "0.3"},
		{json.Number("1e-7"), "", "0.0000001"},
		{json.Number("10.5"), "gb_minutes", "10.5 gb minutes"},
	}
	for _, tt := range tests {
		if got := reportFigure(tt.value, tt.unit); got != tt.want {
			t.Errorf("%v %q: got %q, want %q", tt.value, tt.unit, got, tt.want)
		}
	}
}

func TestReportWidgetError(t *testing.T) {
	tests := map[string]string{
		"":                  "",
		"no_data_yet":       "",
		"no_access":         "you don't have access to this widget's data",
		"query_too_large":   "too much data to read; use a shorter range or add filters to the widget",
		"something_new\x1b": "the widget has no data to show: something_new\ufffd",
	}
	for reason, want := range tests {
		got := ""
		if err := ReportWidgetError(reason); err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", reason, got, want)
		}
	}
}
