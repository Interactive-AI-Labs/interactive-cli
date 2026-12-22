package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
)

func PrintServiceList(out io.Writer, services []deployment.ServiceOutput) error {
	if len(services) == 0 {
		fmt.Fprintln(out, "No services found.")
		return nil
	}

	headers := []string{"NAME", "REVISION", "STATUS", "UPDATED"}
	rows := make([][]string, len(services))
	for i, svc := range services {
		rows[i] = []string{
			svc.Name,
			fmt.Sprintf("%d", svc.Revision),
			svc.Status,
			LocalTime(svc.Updated),
		}
	}

	return PrintTable(out, headers, rows)
}

func printAutoscaling(w io.Writer, as deployment.Autoscaling) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Autoscaling:")
	fmt.Fprintf(w, "  Min Replicas:\t%d\n", as.MinReplicas)
	fmt.Fprintf(w, "  Max Replicas:\t%d\n", as.MaxReplicas)
	if as.CPUPercentage != nil {
		fmt.Fprintf(w, "  CPU%%:\t%d\n", *as.CPUPercentage)
	}
	if as.MemoryPercentage != nil {
		fmt.Fprintf(w, "  Memory%%:\t%d\n", *as.MemoryPercentage)
	}
}

func printHealthcheck(w io.Writer, hc deployment.Healthcheck) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Healthcheck:")
	fmt.Fprintf(w, "  Path:\t%s\n", hc.Path)
	if hc.InitialDelaySeconds != nil {
		fmt.Fprintf(w, "  Initial Delay:\t%ds\n", *hc.InitialDelaySeconds)
	}
}

func PrintServiceDescribe(out io.Writer, svc *deployment.DescribeServiceResponse) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Name:\t%s\n", svc.Name)
	if svc.StackId != "" {
		fmt.Fprintf(w, "Stack Id:\t%s\n", svc.StackId)
	}
	fmt.Fprintf(w, "Revision:\t%d\n", svc.Revision)
	fmt.Fprintf(w, "Status:\t%s\n", svc.Status)
	if svc.Message != "" {
		fmt.Fprintf(w, "Message:\t%s\n", svc.Message)
	}

	if svc.Updated != "" {
		fmt.Fprintf(w, "Updated:\t%s\n", LocalTime(svc.Updated))
	}

	fmt.Fprintf(w, "Port:\t%d\n", svc.ServicePort)
	fmt.Fprintln(w, "Image:")
	fmt.Fprintf(w, "  Type:\t%s\n", svc.Image.Type)
	fmt.Fprintf(w, "  Name:\t%s\n", svc.Image.Name)
	fmt.Fprintf(w, "  Tag:\t%s\n", svc.Image.Tag)
	if svc.Image.Repository != "" {
		fmt.Fprintf(w, "  Repository:\t%s\n", svc.Image.Repository)
	}

	fmt.Fprintln(w, "Resources:")
	fmt.Fprintf(w, "  CPU:\t%s\n", svc.Resources.CPU)
	fmt.Fprintf(w, "  Memory:\t%s\n", svc.Resources.Memory)

	if svc.Autoscaling != nil {
		printAutoscaling(w, *svc.Autoscaling)
	} else {
		fmt.Fprintf(w, "Replicas:\t%d\n", svc.Replicas)
	}

	printEndpoint(w, svc.Endpoint)

	if svc.Healthcheck != nil {
		printHealthcheck(w, *svc.Healthcheck)
	}

	if len(svc.Env) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Environment:")
		for _, e := range svc.Env {
			fmt.Fprintf(w, "  %s=%s\n", e.Name, formatEnvValue(e))
		}
	}

	if len(svc.SecretRefs) > 0 {
		names := make([]string, len(svc.SecretRefs))
		for i, ref := range svc.SecretRefs {
			names[i] = ref.SecretName
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "Secrets:\t%s\n", strings.Join(names, ", "))
	}

	if svc.Schedule != nil {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Schedule:")
		if svc.Schedule.Uptime != "" {
			fmt.Fprintf(w, "  Uptime:\t%s\n", svc.Schedule.Uptime)
		}
		if svc.Schedule.Downtime != "" {
			fmt.Fprintf(w, "  Downtime:\t%s\n", svc.Schedule.Downtime)
		}
		if svc.Schedule.Timezone != "" {
			fmt.Fprintf(w, "  Timezone:\t%s\n", svc.Schedule.Timezone)
		}
	}

	return w.Flush()
}

func PrintServiceRevision(out io.Writer, rev *deployment.ServiceRevisionResponse) error {
	w := NewDescribeWriter(out)
	fmt.Fprintf(w, "Revision:\t%d\n", rev.Revision)
	if rev.StackId != "" {
		fmt.Fprintf(w, "Stack Id:\t%s\n", rev.StackId)
	}
	fmt.Fprintf(w, "Status:\t%s\n", rev.Status)
	if rev.Updated != "" {
		fmt.Fprintf(w, "Updated:\t%s\n", LocalTime(rev.Updated))
	}
	printRevisionAttribution(w, rev.RevisionMeta)

	fmt.Fprintf(w, "Port:\t%d\n", rev.ServicePort)
	fmt.Fprintln(w, "Image:")
	fmt.Fprintf(w, "  Type:\t%s\n", rev.Image.Type)
	fmt.Fprintf(w, "  Name:\t%s\n", rev.Image.Name)
	fmt.Fprintf(w, "  Tag:\t%s\n", rev.Image.Tag)
	if rev.Image.Repository != "" {
		fmt.Fprintf(w, "  Repository:\t%s\n", rev.Image.Repository)
	}

	fmt.Fprintln(w, "Resources:")
	fmt.Fprintf(w, "  CPU:\t%s\n", rev.Resources.CPU)
	fmt.Fprintf(w, "  Memory:\t%s\n", rev.Resources.Memory)

	if rev.Autoscaling != nil {
		printAutoscaling(w, *rev.Autoscaling)
	} else {
		fmt.Fprintf(w, "Replicas:\t%d\n", rev.Replicas)
	}

	printEndpoint(w, rev.Endpoint)

	if rev.Healthcheck != nil {
		printHealthcheck(w, *rev.Healthcheck)
	}

	if len(rev.Env) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Environment:")
		for _, e := range rev.Env {
			fmt.Fprintf(w, "  %s=%s\n", e.Name, formatEnvValue(e))
		}
	}

	if len(rev.SecretRefs) > 0 {
		names := make([]string, len(rev.SecretRefs))
		for i, ref := range rev.SecretRefs {
			names[i] = ref.SecretName
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "Secrets:\t%s\n", strings.Join(names, ", "))
	}

	if rev.Schedule != nil {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Schedule:")
		if rev.Schedule.Uptime != "" {
			fmt.Fprintf(w, "  Uptime:\t%s\n", rev.Schedule.Uptime)
		}
		if rev.Schedule.Downtime != "" {
			fmt.Fprintf(w, "  Downtime:\t%s\n", rev.Schedule.Downtime)
		}
		if rev.Schedule.Timezone != "" {
			fmt.Fprintf(w, "  Timezone:\t%s\n", rev.Schedule.Timezone)
		}
	}

	return w.Flush()
}

func PrintSyncResult(out io.Writer, label string, created, updated, deleted []string) {
	if len(created) > 0 {
		fmt.Fprintf(out, "Created %s: %s\n", label, strings.Join(created, ", "))
	}
	if len(updated) > 0 {
		fmt.Fprintf(out, "Updated %s: %s\n", label, strings.Join(updated, ", "))
	}
	if len(deleted) > 0 {
		fmt.Fprintf(out, "Deleted %s: %s\n", label, strings.Join(deleted, ", "))
	}
	if len(created) == 0 && len(updated) == 0 && len(deleted) == 0 {
		fmt.Fprintf(out, "No changes required; %s already match config.\n", label)
	}
}
