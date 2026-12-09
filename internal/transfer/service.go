package transfer

import (
	"context"
	"errors"
	"io"
	"strings"

	"bson-desk/internal/connection"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Target struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
}

type Format string

const (
	FormatNDJSON    Format = "ndjson"
	FormatJSONArray Format = "json-array"
)

type ImportStrategy string

const (
	ImportSkip       ImportStrategy = "skip"
	ImportReplace    ImportStrategy = "replace"
	ImportRegenerate ImportStrategy = "regenerate"
)

type ExportScope string

const (
	ScopeQuery      ExportScope = "query"
	ScopeSelected   ExportScope = "selected"
	ScopeCollection ExportScope = "collection"
)

type ImportOptions struct {
	Strategy ImportStrategy `json:"strategy"`
}

type ExportOptions struct {
	Scope       ExportScope `json:"scope"`
	Format      Format      `json:"format"`
	Filter      string      `json:"filter"`
	Sort        string      `json:"sort"`
	Projection  string      `json:"projection"`
	Identities  []string    `json:"identities"`
	AllowFields []string    `json:"allowFields"`
	DenyFields  []string    `json:"denyFields"`
}

type Progress struct {
	Total     int64 `json:"total"` // -1 while the export total is unknown
	Processed int64 `json:"processed"`
	Inserted  int64 `json:"inserted"`
	Replaced  int64 `json:"replaced"`
	Skipped   int64 `json:"skipped"`
	Failed    int64 `json:"failed"`
	Unknown   int64 `json:"unknown"` // in-flight write without a definitive result
	Written   int64 `json:"written"` // export records staged; see Committed
}

type ImportResult struct {
	Progress
	Canceled bool `json:"canceled"`
}

type ExportResult struct {
	Progress
	Canceled  bool `json:"canceled"`
	Committed bool `json:"committed"`
}

type collectionSource interface {
	TransferCollection(id, database, collection string) (*mongo.Collection, error)
}

type Service struct {
	source collectionSource
}

func NewService(source collectionSource) *Service {
	return &Service{source: source}
}

func (target Target) validate() error {
	if strings.TrimSpace(target.ConnectionID) == "" || strings.TrimSpace(target.Database) == "" || strings.TrimSpace(target.Collection) == "" {
		return errors.New("connection, database and collection are required")
	}
	return nil
}

func (service *Service) collection(target Target) (*mongo.Collection, error) {
	if service.source == nil {
		return nil, connection.ErrNotConnected
	}
	collection, err := service.source.TransferCollection(target.ConnectionID, target.Database, target.Collection)
	switch {
	case err == nil:
		return collection, nil
	case errors.Is(err, connection.ErrNotConnected):
		return nil, connection.ErrNotConnected
	case errors.Is(err, connection.ErrTransferUnsupported):
		return nil, connection.ErrTransferUnsupported
	default:
		return nil, errors.New("cannot resolve transfer target")
	}
}

func equalID(value any) bson.D {
	return bson.D{{Key: "_id", Value: bson.D{{Key: "$eq", Value: value}}}}
}

type contextReader struct {
	ctx context.Context
	io.Reader
}

func (reader contextReader) Read(buffer []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.Reader.Read(buffer)
}

func isCanceled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
