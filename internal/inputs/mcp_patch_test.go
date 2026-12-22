package inputs

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
	"github.com/google/go-cmp/cmp"
)

func TestBuildMcpUpdatePatch(t *testing.T) {
	credential, empty := "rotated", ""
	for _, tt := range []struct {
		name          string
		input         McpUpdateInput
		flags         []string
		want, wantErr string
	}{
		{name: "no fields", want: `{}`},
		{name: "false clear flags do not update", flags: []string{"clear-env", "clear-secret", "clear-stack-id"}, want: `{}`},
		{name: "memory stays partial", input: McpUpdateInput{Memory: "1G", Endpoint: true, Auth: platform.McpAuth{Type: "none"}}, flags: []string{"memory"}, want: `{"workload":{"memory":"1G"}}`},
		{name: "invalid values reach the API", flags: []string{"memory", "port"}, want: `{"workload":{"memory":"","port":0}}`},
		{name: "public enabled", input: McpUpdateInput{Endpoint: true}, flags: []string{"endpoint"}, want: `{"workload":{"endpoint":true}}`},
		{name: "public disabled", flags: []string{"endpoint"}, want: `{"workload":{"endpoint":false}}`},
		{name: "image tag only", input: McpUpdateInput{ImageTag: "2"}, flags: []string{"image-tag"}, want: `{"workload":{"image":{"tag":"2"}}}`},
		{name: "image name only", input: McpUpdateInput{ImageName: "tools"}, flags: []string{"image-name"}, want: `{"workload":{"image":{"name":"tools"}}}`},
		{name: "image name and tag", input: McpUpdateInput{ImageName: "tools", ImageTag: "2"}, flags: []string{"image-name", "image-tag"}, want: `{"workload":{"image":{"name":"tools","tag":"2"}}}`},
		{name: "image type only", input: McpUpdateInput{ImageType: "platform"}, flags: []string{"image-type"}, want: `{"workload":{"image":{"type":"platform"}}}`},
		{name: "platform image", input: McpUpdateInput{ImageType: "platform", ImageName: "gdrive", ImageTag: "1.0.0"}, flags: []string{"image-type", "image-name", "image-tag"}, want: `{"workload":{"image":{"name":"gdrive","tag":"1.0.0","type":"platform"}}}`},
		{name: "image unchanged", input: McpUpdateInput{ImageName: "tools", ImageTag: "2"}, want: `{}`},
		{name: "assign stack", input: McpUpdateInput{StackId: "tools"}, flags: []string{"stack-id"}, want: `{"workload":{"stack_id":"tools"}}`},
		{name: "clear stack", input: McpUpdateInput{ClearStackID: true}, want: `{"workload":{"stack_id":null}}`},
		{name: "empty stack", flags: []string{"stack-id"}, want: `{"workload":{"stack_id":""}}`},
		{name: "conflicting stack flags", input: McpUpdateInput{ClearStackID: true}, flags: []string{"stack-id"}, wantErr: "--clear-stack-id cannot be combined with --stack-id"},
		{name: "schedule uptime", input: McpUpdateInput{ScheduleUptime: "Mon-Fri 07:30-20:30", ScheduleTimezone: "UTC"}, flags: []string{"schedule-uptime", "schedule-timezone"}, want: `{"workload":{"schedule":{"timezone":"UTC","uptime":"Mon-Fri 07:30-20:30"}}}`},
		{name: "schedule downtime only", input: McpUpdateInput{ScheduleDowntime: "Sat-Sun 00:00-24:00"}, flags: []string{"schedule-downtime"}, want: `{"workload":{"schedule":{"downtime":"Sat-Sun 00:00-24:00"}}}`},
		{name: "schedule timezone only", input: McpUpdateInput{ScheduleTimezone: "Europe/Berlin"}, flags: []string{"schedule-timezone"}, want: `{"workload":{"schedule":{"timezone":"Europe/Berlin"}}}`},
		{name: "schedule unchanged", input: McpUpdateInput{ScheduleDowntime: "Sat-Sun 00:00-24:00"}, want: `{}`},
		{name: "clear schedule", input: McpUpdateInput{ClearSchedule: true}, want: `{"workload":{"schedule":null}}`},
		{name: "conflicting schedule flags", input: McpUpdateInput{ClearSchedule: true}, flags: []string{"schedule-uptime"}, wantErr: "--clear-schedule cannot be combined with --schedule-* flags"},
		{name: "replicas", input: McpUpdateInput{Scale: McpScaleInput{Replicas: 3}}, flags: []string{"replicas"}, want: `{"workload":{"replicas":3}}`},
		{name: "zero replicas reach the API", flags: []string{"replicas"}, want: `{"workload":{"replicas":0}}`},
		{name: "one autoscaling field stays partial", input: McpUpdateInput{Scale: McpScaleInput{AutoscalingMax: 5}}, flags: []string{"autoscaling-max-replicas"}, want: `{"workload":{"autoscaling":{"max_replicas":5}}}`},
		{name: "autoscaling", input: McpUpdateInput{Scale: McpScaleInput{AutoscalingMin: 1, AutoscalingMax: 3, AutoscalingCPU: 70, AutoscalingMemory: 80}}, flags: []string{"autoscaling-min-replicas", "autoscaling-max-replicas", "autoscaling-cpu-percentage", "autoscaling-memory-percentage"}, want: `{"workload":{"autoscaling":{"min_replicas":1,"max_replicas":3,"cpu_percentage":70,"memory_percentage":80}}}`},
		{name: "conflicting scale flags", flags: []string{"replicas", "autoscaling-max-replicas"}, wantErr: "--replicas and --autoscaling-* flags are mutually exclusive"},
		{name: "healthcheck", input: McpUpdateInput{HealthcheckPath: "/health", HealthcheckInitialDelay: 5}, flags: []string{"healthcheck-path", "healthcheck-initial-delay"}, want: `{"workload":{"healthcheck":{"path":"/health","initial_delay_seconds":5}}}`},
		{name: "healthcheck delay stays partial", flags: []string{"healthcheck-initial-delay"}, want: `{"workload":{"healthcheck":{"initial_delay_seconds":0}}}`},
		{name: "clear healthcheck", input: McpUpdateInput{ClearHealthcheck: true}, want: `{"workload":{"healthcheck":null}}`},
		{name: "conflicting healthcheck flags", input: McpUpdateInput{ClearHealthcheck: true}, flags: []string{"healthcheck-path"}, wantErr: "--clear-healthcheck cannot be combined with --healthcheck-* flags"},
		{name: "env replacement", input: McpUpdateInput{EnvVars: []string{"ENV=dev", "EMPTY="}}, flags: []string{"env"}, want: `{"workload":{"env":[{"name":"ENV","value":"dev"},{"name":"EMPTY","value":""}]}}`},
		{name: "secret replacement", input: McpUpdateInput{SecretRefs: []string{"first", "second"}}, flags: []string{"secret"}, want: `{"workload":{"secret_refs":["first","second"]}}`},
		{name: "clear env", input: McpUpdateInput{ClearEnv: true}, want: `{"workload":{"env":[]}}`},
		{name: "clear secrets", input: McpUpdateInput{ClearSecret: true}, want: `{"workload":{"secret_refs":[]}}`},
		{name: "credential only", input: McpUpdateInput{Auth: platform.McpAuth{Credential: &credential}}, flags: []string{"credential"}, want: `{"auth":{"credential":"rotated"}}`},
		{name: "credential from stdin", input: McpUpdateInput{Auth: platform.McpAuth{Credential: &credential}}, flags: []string{"credential-stdin"}, want: `{"auth":{"credential":"rotated"}}`},
		{name: "clear authentication", input: McpUpdateInput{Auth: platform.McpAuth{Type: "none", Credential: &empty}}, flags: []string{"auth-type", "credential"}, want: `{"auth":{"credential":"","type":"none"}}`},
		{name: "empty prefix", input: McpUpdateInput{Auth: platform.McpAuth{HeaderPrefix: &empty}}, flags: []string{"auth-header-prefix"}, want: `{"auth":{"header_prefix":""}}`},
		{name: "description only", input: McpUpdateInput{Description: "notes"}, flags: []string{"description"}, want: `{"description":"notes"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			patch, err := BuildMcpUpdatePatch(
				tt.input,
				func(flag string) bool { return slices.Contains(tt.flags, flag) },
			)
			message, got := "", ""
			if err != nil {
				message = err.Error()
			} else {
				encoded, err := json.Marshal(patch)
				if err != nil {
					t.Fatal(err)
				}
				got = string(encoded)
			}
			if diff := cmp.Diff([]string{tt.want, tt.wantErr}, []string{got, message}); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}
