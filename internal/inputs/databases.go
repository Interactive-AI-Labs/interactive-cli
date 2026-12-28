package inputs

import (
	"fmt"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/deployment"
)

type DatabaseInput struct {
	Instances       int
	PostgresVersion string
	CPU             string
	Memory          string
	MaxConnections  *int
	StorageSize     string
	Extensions      []string
	BackupSchedule  string
	BackupRetention string
	StackId         string
}

type RestoreInput struct {
	DatabaseInput
	SourceDatabase string
	TargetTime     string
}

func BuildDatabaseRequestBody(in DatabaseInput) (deployment.CreateDatabaseBody, error) {
	body := deployment.CreateDatabaseBody{
		Instances:       in.Instances,
		PostgresVersion: in.PostgresVersion,
		Resources: deployment.Resources{
			CPU:    in.CPU,
			Memory: in.Memory,
		},
		MaxConnections: in.MaxConnections,
		Storage: deployment.DatabaseStorageConfig{
			Size: in.StorageSize,
		},
		Extensions: in.Extensions,
	}

	if in.BackupSchedule != "" || in.BackupRetention != "" {
		body.Backup = &deployment.DatabaseBackupConfig{
			Schedule:        in.BackupSchedule,
			RetentionPolicy: in.BackupRetention,
		}
	}

	body.StackId = in.StackId

	return body, nil
}

func BuildRestoreRequestBody(in RestoreInput) (deployment.RestoreDatabaseBody, error) {
	base, err := BuildDatabaseRequestBody(in.DatabaseInput)
	if err != nil {
		return deployment.RestoreDatabaseBody{}, err
	}

	return deployment.RestoreDatabaseBody{
		CreateDatabaseBody: base,
		SourceDatabase:     in.SourceDatabase,
		TargetTime:         in.TargetTime,
	}, nil
}

var DatabaseUpdateFlags = struct {
	Instances       string
	PostgresVersion string
	CPU             string
	Memory          string
	MaxConnections  string
	StorageSize     string
	Extensions      string
	BackupSchedule  string
	BackupRetention string
	StackId         string
}{
	Instances:       "instances",
	PostgresVersion: "postgres-version",
	CPU:             "cpu",
	Memory:          "memory",
	MaxConnections:  "max-connections",
	StorageSize:     "storage-size",
	Extensions:      "extensions",
	BackupSchedule:  "backup-schedule",
	BackupRetention: "backup-retention",
	StackId:         "stack-id",
}

func BuildDatabaseUpdatePatch(
	in DatabaseInput,
	clearBackup, clearStackId bool,
	changed func(string) bool,
) (deployment.UpdatePatch, error) {
	f := DatabaseUpdateFlags
	patch := deployment.UpdatePatch{}

	backupFlags := []string{f.BackupSchedule, f.BackupRetention}
	if clearBackup && anyChanged(changed, backupFlags...) {
		return nil, fmt.Errorf(
			"--clear-backup cannot be combined with --backup-schedule or --backup-retention",
		)
	}

	if changed(f.Instances) {
		if err := setJSON(patch, "instances", in.Instances); err != nil {
			return nil, err
		}
	}

	if changed(f.PostgresVersion) {
		if err := setJSON(patch, "postgresVersion", in.PostgresVersion); err != nil {
			return nil, err
		}
	}

	if anyChanged(changed, f.CPU, f.Memory) {
		res := map[string]any{}
		if changed(f.CPU) {
			res["cpu"] = in.CPU
		}
		if changed(f.Memory) {
			res["memory"] = in.Memory
		}
		if err := setJSON(patch, "resources", res); err != nil {
			return nil, err
		}
	}

	if changed(f.MaxConnections) {
		if err := setJSON(patch, "maxConnections", in.MaxConnections); err != nil {
			return nil, err
		}
	}

	if changed(f.StorageSize) {
		if err := setJSON(patch, "storage", map[string]any{"size": in.StorageSize}); err != nil {
			return nil, err
		}
	}

	if changed(f.Extensions) {
		if err := setJSON(patch, "extensions", in.Extensions); err != nil {
			return nil, err
		}
	}

	switch {
	case clearBackup:
		patch["backup"] = []byte("null")
	case anyChanged(changed, backupFlags...):
		backup := map[string]any{}
		if changed(f.BackupSchedule) {
			backup["schedule"] = in.BackupSchedule
		}
		if changed(f.BackupRetention) {
			backup["retentionPolicy"] = in.BackupRetention
		}
		if err := setJSON(patch, "backup", backup); err != nil {
			return nil, err
		}
	}

	if err := setStackIdPatch(patch, in.StackId, changed(f.StackId), clearStackId); err != nil {
		return nil, err
	}

	return patch, nil
}
