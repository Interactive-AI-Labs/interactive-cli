package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Snapshot is a report set up once, as the platform returns it.
type Snapshot struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	FolderID    *string             `json:"folder_id"`
	AgentIDs    []string            `json:"agent_ids"`
	Template    *string             `json:"template"`
	Covers      []string            `json:"covers"`
	Timezone    string              `json:"timezone"`
	Schedule    *string             `json:"schedule"`
	ScheduleOn  bool                `json:"schedule_on"`
	Formats     []string            `json:"formats"`
	Recipients  []SnapshotRecipient `json:"recipients"`
	Script      string              `json:"script"`
	Pyproject   string              `json:"pyproject"`
	NextRunAt   *string             `json:"next_run_at"`
	LastFile    *SnapshotFile       `json:"last_file"`
	CreatedAt   string              `json:"created_at"`
	UpdatedAt   string              `json:"updated_at"`
	UpdatedBy   *string             `json:"updated_by"`
}

type SnapshotRecipient struct {
	ChannelID string   `json:"channel_id"`
	To        []string `json:"to"`
}

// SnapshotFile is one generated report; Formats maps each format to its file store id.
type SnapshotFile struct {
	ID           string            `json:"id"`
	SnapshotID   string            `json:"snapshot_id"`
	SnapshotName string            `json:"snapshot_name"`
	Name         string            `json:"name"`
	Trigger      string            `json:"trigger"`
	Schedule     *string           `json:"schedule"`
	Status       string            `json:"status"`
	Reason       *string           `json:"reason"`
	From         string            `json:"from"`
	To           string            `json:"to"`
	Timezone     string            `json:"timezone"`
	Formats      map[string]string `json:"formats"`
	CreatedAt    string            `json:"created_at"`
	FinishedAt   *string           `json:"finished_at"`
}

// Statuses of a snapshot file.
const (
	SnapshotFileReady  = "ready"
	SnapshotFileFailed = "failed"
)

// SnapshotBody is the body of POST and PUT …/snapshots: the whole snapshot.
type SnapshotBody struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	FolderID    *string             `json:"folder_id"`
	AgentIDs    []string            `json:"agent_ids"`
	Template    *string             `json:"template"`
	Covers      []string            `json:"covers,omitempty"`
	Timezone    string              `json:"timezone,omitempty"`
	Schedule    *string             `json:"schedule"`
	ScheduleOn  bool                `json:"schedule_on"`
	Formats     []string            `json:"formats"`
	Recipients  []SnapshotRecipient `json:"recipients"`
	Script      string              `json:"script,omitempty"`
	Pyproject   string              `json:"pyproject,omitempty"`
}

// GenerateSnapshotBody is the body of POST …/snapshots/{id}/generate; From is included, To is not.
type GenerateSnapshotBody struct {
	From string `json:"from"`
	To   string `json:"to"`
	Send bool   `json:"send"`
}

// SnapshotListOptions filter GET …/snapshots; FolderID "none" lists those in no folder.
type SnapshotListOptions struct {
	FolderID string `url:"folder_id,omitempty"`
	AgentID  string `url:"agent_id,omitempty"`
}

type SnapshotFileListOptions struct {
	FolderID   string `url:"folder_id,omitempty"`
	AgentID    string `url:"agent_id,omitempty"`
	SnapshotID string `url:"snapshot_id,omitempty"`
	Page       int    `url:"page,omitempty"`
	Limit      int    `url:"limit,omitempty"`
}

type SnapshotFilePage struct {
	Files []SnapshotFile `json:"files"`
	Meta  PageMeta       `json:"meta"`
}

func projectPath(projectID, collection string, segments ...string) string {
	path := fmt.Sprintf("/api/platform/v1/projects/%s/%s", url.PathEscape(projectID), collection)
	for _, s := range segments {
		path += "/" + url.PathEscape(s)
	}
	return path
}

func (c *APIClient) ListSnapshots(
	ctx context.Context,
	projectID string,
	opts SnapshotListOptions,
) ([]Snapshot, json.RawMessage, error) {
	return reportsCall[[]Snapshot](
		c, ctx, http.MethodGet, projectPath(projectID, "snapshots"), opts, nil, "list snapshots",
	)
}

func (c *APIClient) GetSnapshot(
	ctx context.Context,
	projectID, snapshotID string,
) (Snapshot, json.RawMessage, error) {
	return reportsCall[Snapshot](
		c, ctx, http.MethodGet, projectPath(projectID, "snapshots", snapshotID), nil, nil,
		"get snapshot",
	)
}

// SaveSnapshot creates a snapshot when snapshotID is empty, else replaces that snapshot.
func (c *APIClient) SaveSnapshot(
	ctx context.Context,
	projectID, snapshotID string,
	body SnapshotBody,
) (Snapshot, error) {
	method, path := http.MethodPost, projectPath(projectID, "snapshots")
	if snapshotID != "" {
		method, path = http.MethodPut, projectPath(projectID, "snapshots", snapshotID)
	}
	snapshot, _, err := reportsCall[Snapshot](c, ctx, method, path, nil, body, "save snapshot")
	return snapshot, err
}

func (c *APIClient) DeleteSnapshot(ctx context.Context, projectID, snapshotID string) error {
	const action = "delete snapshot"
	req, err := c.newRequest(
		ctx, http.MethodDelete, projectPath(projectID, "snapshots", snapshotID),
	)
	if err != nil {
		return err
	}
	_, err = c.doAndReadWith(req, action, reportRefusal(action))
	return err
}

// GenerateSnapshot starts a file and answers it without waiting for it.
func (c *APIClient) GenerateSnapshot(
	ctx context.Context,
	projectID, snapshotID string,
	body GenerateSnapshotBody,
) (SnapshotFile, error) {
	file, _, err := reportsCall[SnapshotFile](
		c, ctx, http.MethodPost, projectPath(projectID, "snapshots", snapshotID, "generate"),
		nil, body, "generate snapshot file",
	)
	return file, err
}

// ListSnapshotFiles lists files, newest first.
func (c *APIClient) ListSnapshotFiles(
	ctx context.Context,
	projectID string,
	opts SnapshotFileListOptions,
) (SnapshotFilePage, json.RawMessage, error) {
	return reportsCall[SnapshotFilePage](
		c, ctx, http.MethodGet, projectPath(projectID, "snapshot-files"), opts, nil,
		"list snapshot files",
	)
}
