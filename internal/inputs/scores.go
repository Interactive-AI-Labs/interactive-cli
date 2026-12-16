package inputs

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Interactive-AI-Labs/interactive-cli/internal/clients/platform"
)

var DefaultScoreColumns = []string{
	"id",
	"name",
	"data_type",
	"value",
	"source",
	"timestamp",
	"trace_id",
}

var AllScoreColumns = []string{
	"id",
	"name",
	"data_type",
	"value",
	"source",
	"timestamp",
	"trace_id",
	"observation_id",
	"session_id",
	"environment",
	"config_id",
	"user_id",
	"comment",
}

type ScoreCreateInput struct {
	ID            string
	Name          string
	TraceID       string
	ObservationID string
	SessionID     string
	DataType      string
	Value         string
	Comment       string
	MetadataJSON  string
	Environment   string
	ConfigID      string
	QueueID       string
}

func PrepareScoreListOptions(opts platform.ScoreListOptions) (platform.ScoreListOptions, error) {
	if err := validateTimestamp(opts.FromTimestamp, "from-timestamp"); err != nil {
		return opts, err
	}
	if err := validateTimestamp(opts.ToTimestamp, "to-timestamp"); err != nil {
		return opts, err
	}
	if opts.Limit < 0 {
		return opts, fmt.Errorf("limit must be non-negative, got %d", opts.Limit)
	}
	if opts.Value != "" && strings.TrimSpace(opts.Operator) == "" {
		opts.Operator = "="
	}
	if opts.Value != "" && (opts.MinValue != nil || opts.MaxValue != nil) {
		return opts, fmt.Errorf(
			"--value/--operator cannot be combined with --min-value/--max-value",
		)
	}
	if opts.MinValue != nil && opts.MaxValue != nil && *opts.MinValue > *opts.MaxValue {
		return opts, fmt.Errorf("--min-value cannot be greater than --max-value")
	}
	return opts, nil
}

func BuildScoreCreateBody(input ScoreCreateInput) (platform.ScoreCreateBody, error) {
	valueRaw := strings.TrimSpace(input.Value)

	dataType := strings.ToUpper(strings.TrimSpace(input.DataType))
	if dataType == "" {
		dataType = "NUMERIC"
	}

	parsedValue, err := parseScoreValue(dataType, valueRaw)
	if err != nil {
		return platform.ScoreCreateBody{}, err
	}

	body := platform.ScoreCreateBody{
		ID:            strings.TrimSpace(input.ID),
		Name:          strings.TrimSpace(input.Name),
		TraceID:       strings.TrimSpace(input.TraceID),
		ObservationID: strings.TrimSpace(input.ObservationID),
		SessionID:     strings.TrimSpace(input.SessionID),
		DataType:      dataType,
		Value:         parsedValue,
		Comment:       strings.TrimSpace(input.Comment),
		Environment:   strings.TrimSpace(input.Environment),
		ConfigID:      strings.TrimSpace(input.ConfigID),
		QueueID:       strings.TrimSpace(input.QueueID),
	}

	if strings.TrimSpace(input.MetadataJSON) != "" {
		metadata, err := parseJSONObject(
			input.MetadataJSON,
			"--metadata-json",
		)
		if err != nil {
			return platform.ScoreCreateBody{}, err
		}
		body.Metadata = metadata
	}

	return body, nil
}

// BuildAnnotationUpdateBody reads --value by --data-type; without one, a number is the value and anything else a label.
func BuildAnnotationUpdateBody(
	value, dataType string,
	comment, queueID *string,
) (platform.AnnotationUpdateBody, error) {
	value = strings.TrimSpace(value)
	dataType = strings.ToUpper(strings.TrimSpace(dataType))
	if dataType == "" {
		if _, err := strconv.ParseFloat(value, 64); err == nil {
			dataType = "NUMERIC"
		} else {
			dataType = "CATEGORICAL"
		}
	}
	parsed, err := parseScoreValue(dataType, value)
	if err != nil {
		return platform.AnnotationUpdateBody{}, err
	}
	annotation := platform.AnnotationFromScore(
		platform.ScoreCreateBody{DataType: dataType, Value: parsed},
	)
	return platform.AnnotationUpdateBody{
		Value:       annotation.Value,
		StringValue: annotation.StringValue,
		Comment:     comment,
		QueueID:     queueID,
	}, nil
}

// CheckAnnotationCreate refuses a signed-in create the annotation route can't take.
func CheckAnnotationCreate(id, configID string) error {
	if strings.TrimSpace(id) != "" {
		return errors.New("--id needs a project API key; signed in, Platform derives the score ID")
	}
	if strings.TrimSpace(configID) == "" {
		return errors.New("signed in, a score needs --config-id; iai score-configs list shows them")
	}
	return nil
}

func parseScoreValue(dataType, raw string) (any, error) {
	switch dataType {
	case "BOOLEAN":
		switch strings.ToLower(raw) {
		case "true", "1", "yes":
			return 1, nil
		case "false", "0", "no":
			return 0, nil
		default:
			return nil, fmt.Errorf(
				"invalid BOOLEAN score value %q; use true, false, 1, 0, yes, or no",
				raw,
			)
		}
	case "NUMERIC":
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid NUMERIC score value %q", raw)
		}
		return value, nil
	default:
		return raw, nil
	}
}
