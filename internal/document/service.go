package document

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"bson-desk/internal/connection"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	DefaultLimit int64 = 100
	MaxLimit     int64 = 500
)

var ErrDocumentStale = errors.New("document no longer exists")

type RawReader interface {
	FindDocuments(context.Context, string, string, string, connection.FindOptions) ([]bson.Raw, error)
	CountDocuments(context.Context, string, string, string, any) (int64, error)
	FindOneDocument(context.Context, string, string, string, any) (bson.Raw, error)
	InsertDocument(context.Context, string, string, string, any) (any, error)
	ReplaceDocument(context.Context, string, string, string, any, any) (int64, int64, error)
	DeleteDocument(context.Context, string, string, string, any) (int64, error)
	ListIndexes(context.Context, string, string, string) ([]connection.IndexInfo, error)
}

type FindInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Filter       string `json:"filter"`
	Sort         string `json:"sort"`
	Projection   string `json:"projection"`
	Skip         int64  `json:"skip"`
	Limit        int64  `json:"limit"`
}

type DocumentRow struct {
	Identity string `json:"identity"`
	Document string `json:"document"`
}

type Page struct {
	Documents []DocumentRow `json:"documents"`
	Count     int           `json:"count"`
	Total     int64         `json:"total"`
	Skip      int64         `json:"skip"`
	Limit     int64         `json:"limit"`
}

type GetInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Identity     string `json:"identity"`
}

type DocumentResult struct {
	Identity string `json:"identity"`
	Document string `json:"document"`
}

type InsertInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Document     string `json:"document"`
}

type InsertResult struct {
	Identity string `json:"identity"`
}

type ReplaceInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Identity     string `json:"identity"`
	Replacement  string `json:"replacement"`
}

type ReplaceResult struct {
	MatchedCount  int64 `json:"matchedCount"`
	ModifiedCount int64 `json:"modifiedCount"`
}

type DeleteInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Identity     string `json:"identity"`
}

type DeleteResult struct {
	DeletedCount int64 `json:"deletedCount"`
}

type IndexInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
}

// UpdateInput remains as a compatibility binding while the frontend migrates
// from the old editor to ReplaceInput.
type UpdateInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Filter       string `json:"filter"`
	Replacement  string `json:"replacement"`
}

type UpdateResult = ReplaceResult

type Service struct {
	reader RawReader
}

func NewService(reader RawReader) *Service {
	return &Service{reader: reader}
}

func (service *Service) Find(ctx context.Context, input FindInput) (Page, error) {
	connectionID, database, collection, err := service.validateTarget(input.ConnectionID, input.Database, input.Collection)
	if err != nil {
		return Page{}, err
	}
	filter, err := parseDocument("filter", input.Filter, false)
	if err != nil {
		return Page{}, err
	}
	if filter == nil {
		filter = bson.D{}
	}
	sortDocument, err := parseDocument("sort", input.Sort, false)
	if err != nil {
		return Page{}, err
	}
	projection, err := parseDocument("projection", input.Projection, false)
	if err != nil {
		return Page{}, err
	}
	if projectionExcludesID(projection) {
		return Page{}, errors.New("projection cannot exclude _id because document identity is required")
	}
	if input.Skip < 0 {
		return Page{}, errors.New("skip cannot be negative")
	}

	limit := input.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	total, err := service.reader.CountDocuments(ctx, connectionID, database, collection, filter)
	if err != nil {
		return Page{}, err
	}
	skip := input.Skip
	if skip >= total {
		skip = max(0, total-1) / limit * limit
	}
	options := connection.FindOptions{Filter: filter, Skip: skip, Limit: limit}
	if len(sortDocument) > 0 {
		options.Sort = sortDocument
	}
	if len(projection) > 0 {
		options.Projection = projection
	}
	documents, err := service.reader.FindDocuments(ctx, connectionID, database, collection, options)
	if err != nil {
		return Page{}, err
	}

	page := Page{
		Documents: make([]DocumentRow, 0, len(documents)),
		Count:     len(documents),
		Total:     total,
		Skip:      skip,
		Limit:     limit,
	}
	for _, raw := range documents {
		identity, err := identityFromRaw(raw)
		if err != nil {
			return Page{}, err
		}
		document, err := encodeDocument(raw)
		if err != nil {
			return Page{}, err
		}
		page.Documents = append(page.Documents, DocumentRow{Identity: identity, Document: document})
	}
	return page, nil
}

func (service *Service) Get(ctx context.Context, input GetInput) (DocumentResult, error) {
	connectionID, database, collection, err := service.validateTarget(input.ConnectionID, input.Database, input.Collection)
	if err != nil {
		return DocumentResult{}, err
	}
	identity, identityJSON, err := parseIdentity(input.Identity)
	if err != nil {
		return DocumentResult{}, err
	}
	raw, err := service.reader.FindOneDocument(ctx, connectionID, database, collection, identity)
	if errors.Is(err, connection.ErrDocumentNotFound) {
		return DocumentResult{}, ErrDocumentStale
	}
	if err != nil {
		return DocumentResult{}, err
	}
	document, err := encodeDocument(raw)
	if err != nil {
		return DocumentResult{}, err
	}
	return DocumentResult{Identity: identityJSON, Document: document}, nil
}

func (service *Service) Insert(ctx context.Context, input InsertInput) (InsertResult, error) {
	connectionID, database, collection, err := service.validateTarget(input.ConnectionID, input.Database, input.Collection)
	if err != nil {
		return InsertResult{}, err
	}
	document, err := parseDocument("insert document", input.Document, true)
	if err != nil {
		return InsertResult{}, err
	}
	insertedID, err := service.reader.InsertDocument(ctx, connectionID, database, collection, document)
	if err != nil {
		return InsertResult{}, err
	}
	identity, err := encodeIdentity(bson.D{{Key: "_id", Value: insertedID}})
	if err != nil {
		return InsertResult{}, err
	}
	return InsertResult{Identity: identity}, nil
}

func (service *Service) Replace(ctx context.Context, input ReplaceInput) (ReplaceResult, error) {
	connectionID, database, collection, err := service.validateTarget(input.ConnectionID, input.Database, input.Collection)
	if err != nil {
		return ReplaceResult{}, err
	}
	identity, _, err := parseIdentity(input.Identity)
	if err != nil {
		return ReplaceResult{}, err
	}
	replacement, err := parseDocument("replacement document", input.Replacement, true)
	if err != nil {
		return ReplaceResult{}, err
	}
	for _, element := range replacement {
		if strings.HasPrefix(element.Key, "$") {
			return ReplaceResult{}, errors.New("replacement document cannot contain update operators")
		}
	}
	replacement = removeKey(replacement, "_id")

	matched, modified, err := service.reader.ReplaceDocument(ctx, connectionID, database, collection, identity, replacement)
	if err != nil {
		return ReplaceResult{}, err
	}
	if matched == 0 {
		return ReplaceResult{}, ErrDocumentStale
	}
	return ReplaceResult{MatchedCount: matched, ModifiedCount: modified}, nil
}

func (service *Service) Delete(ctx context.Context, input DeleteInput) (DeleteResult, error) {
	connectionID, database, collection, err := service.validateTarget(input.ConnectionID, input.Database, input.Collection)
	if err != nil {
		return DeleteResult{}, err
	}
	identity, _, err := parseIdentity(input.Identity)
	if err != nil {
		return DeleteResult{}, err
	}
	deleted, err := service.reader.DeleteDocument(ctx, connectionID, database, collection, identity)
	if err != nil {
		return DeleteResult{}, err
	}
	if deleted == 0 {
		return DeleteResult{}, ErrDocumentStale
	}
	return DeleteResult{DeletedCount: deleted}, nil
}

func (service *Service) ListIndexes(ctx context.Context, input IndexInput) ([]connection.IndexInfo, error) {
	connectionID, database, collection, err := service.validateTarget(input.ConnectionID, input.Database, input.Collection)
	if err != nil {
		return nil, err
	}
	return service.reader.ListIndexes(ctx, connectionID, database, collection)
}

func (service *Service) Update(ctx context.Context, input UpdateInput) (UpdateResult, error) {
	return service.Replace(ctx, ReplaceInput{
		ConnectionID: input.ConnectionID,
		Database:     input.Database,
		Collection:   input.Collection,
		Identity:     input.Filter,
		Replacement:  input.Replacement,
	})
}

func (service *Service) validateTarget(connectionID string, database string, collection string) (string, string, string, error) {
	if service.reader == nil {
		return "", "", "", errors.New("document reader is required")
	}
	connectionID = strings.TrimSpace(connectionID)
	database = strings.TrimSpace(database)
	collection = strings.TrimSpace(collection)
	if connectionID == "" {
		return "", "", "", errors.New("connection id is required")
	}
	if database == "" {
		return "", "", "", errors.New("database is required")
	}
	if collection == "" {
		return "", "", "", errors.New("collection is required")
	}
	return connectionID, database, collection, nil
}

func parseDocument(name string, value string, required bool) (bson.D, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		if required {
			return nil, fmt.Errorf("%s is required", name)
		}
		return nil, nil
	}
	var document bson.D
	if err := bson.UnmarshalExtJSON([]byte(trimmed), false, &document); err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	if len(document) == 0 && !required {
		return nil, nil
	}
	return document, nil
}

func parseIdentity(value string) (bson.D, string, error) {
	identity, err := parseDocument("document identity", value, true)
	if err != nil {
		return nil, "", err
	}
	if len(identity) != 1 || identity[0].Key != "_id" {
		return nil, "", errors.New("document identity must contain exactly one _id field")
	}
	encoded, err := encodeIdentity(identity)
	if err != nil {
		return nil, "", err
	}
	filter := bson.D{{Key: "_id", Value: bson.D{{Key: "$eq", Value: identity[0].Value}}}}
	return filter, encoded, nil
}

func identityFromRaw(raw bson.Raw) (string, error) {
	value, err := raw.LookupErr("_id")
	if err != nil {
		return "", errors.New("query result does not contain required _id field")
	}
	return encodeIdentity(bson.D{{Key: "_id", Value: value}})
}

func encodeIdentity(identity bson.D) (string, error) {
	encoded, err := bson.MarshalExtJSON(identity, true, false)
	if err != nil {
		return "", fmt.Errorf("encode document identity: %w", err)
	}
	return string(encoded), nil
}

func encodeDocument(raw bson.Raw) (string, error) {
	encoded, err := bson.MarshalExtJSON(raw, true, false)
	if err != nil {
		return "", fmt.Errorf("encode document: %w", err)
	}
	return string(encoded), nil
}

func projectionExcludesID(projection bson.D) bool {
	for _, element := range projection {
		if element.Key != "_id" {
			continue
		}
		switch value := element.Value.(type) {
		case bool:
			return !value
		case int32:
			return value == 0
		case int64:
			return value == 0
		case float64:
			return value == 0
		}
	}
	return false
}

func removeKey(document bson.D, key string) bson.D {
	result := make(bson.D, 0, len(document))
	for _, element := range document {
		if element.Key != key {
			result = append(result, element)
		}
	}
	return result
}

func hasKey(document bson.D, key string) bool {
	for _, element := range document {
		if element.Key == key {
			return true
		}
	}
	return false
}
