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

type RawReader interface {
	FindDocuments(
		ctx context.Context,
		connectionID string,
		database string,
		collection string,
		options connection.FindOptions,
	) ([]bson.Raw, error)
	ReplaceDocument(
		ctx context.Context,
		connectionID string,
		database string,
		collection string,
		filter any,
		replacement any,
	) (int64, int64, error)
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

type Page struct {
	Documents []string `json:"documents"`
	Count     int      `json:"count"`
	Skip      int64    `json:"skip"`
	Limit     int64    `json:"limit"`
}

type UpdateInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Filter       string `json:"filter"`
	Replacement  string `json:"replacement"`
}

type UpdateResult struct {
	MatchedCount  int64 `json:"matchedCount"`
	ModifiedCount int64 `json:"modifiedCount"`
}

type Service struct {
	reader RawReader
}

func NewService(reader RawReader) *Service {
	return &Service{reader: reader}
}

func (service *Service) Find(ctx context.Context, input FindInput) (Page, error) {
	if service.reader == nil {
		return Page{}, errors.New("document reader is required")
	}
	if strings.TrimSpace(input.ConnectionID) == "" {
		return Page{}, errors.New("connection id is required")
	}
	if strings.TrimSpace(input.Database) == "" {
		return Page{}, errors.New("database is required")
	}
	if strings.TrimSpace(input.Collection) == "" {
		return Page{}, errors.New("collection is required")
	}

	filter, err := parseDocument("filter", input.Filter, false)
	if err != nil {
		return Page{}, err
	}
	if filter == nil {
		filter = bson.D{}
	}
	sort, err := parseDocument("sort", input.Sort, false)
	if err != nil {
		return Page{}, err
	}
	projection, err := parseDocument("projection", input.Projection, false)
	if err != nil {
		return Page{}, err
	}
	var sortOption any
	if len(sort) > 0 {
		sortOption = sort
	}
	var projectionOption any
	if len(projection) > 0 {
		projectionOption = projection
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

	documents, err := service.reader.FindDocuments(
		ctx,
		strings.TrimSpace(input.ConnectionID),
		strings.TrimSpace(input.Database),
		strings.TrimSpace(input.Collection),
		connection.FindOptions{
			Filter:     filter,
			Sort:       sortOption,
			Projection: projectionOption,
			Skip:       input.Skip,
			Limit:      limit,
		},
	)
	if err != nil {
		return Page{}, err
	}

	page := Page{
		Documents: make([]string, 0, len(documents)),
		Count:     len(documents),
		Skip:      input.Skip,
		Limit:     limit,
	}
	for _, raw := range documents {
		encoded, err := bson.MarshalExtJSON(raw, false, false)
		if err != nil {
			return Page{}, fmt.Errorf("encode document: %w", err)
		}
		page.Documents = append(page.Documents, string(encoded))
	}

	return page, nil
}

func (service *Service) Update(ctx context.Context, input UpdateInput) (UpdateResult, error) {
	if service.reader == nil {
		return UpdateResult{}, errors.New("document reader is required")
	}
	if strings.TrimSpace(input.ConnectionID) == "" {
		return UpdateResult{}, errors.New("connection id is required")
	}
	if strings.TrimSpace(input.Database) == "" {
		return UpdateResult{}, errors.New("database is required")
	}
	if strings.TrimSpace(input.Collection) == "" {
		return UpdateResult{}, errors.New("collection is required")
	}

	filter, err := parseDocument("update filter", input.Filter, true)
	if err != nil {
		return UpdateResult{}, err
	}
	if !hasKey(filter, "_id") {
		return UpdateResult{}, errors.New("update filter must contain _id")
	}
	replacement, err := parseDocument("replacement", input.Replacement, true)
	if err != nil {
		return UpdateResult{}, err
	}
	for _, element := range replacement {
		if strings.HasPrefix(element.Key, "$") {
			return UpdateResult{}, errors.New("replacement cannot contain update operators")
		}
	}

	matched, modified, err := service.reader.ReplaceDocument(
		ctx,
		strings.TrimSpace(input.ConnectionID),
		strings.TrimSpace(input.Database),
		strings.TrimSpace(input.Collection),
		filter,
		replacement,
	)
	if err != nil {
		return UpdateResult{}, err
	}

	return UpdateResult{MatchedCount: matched, ModifiedCount: modified}, nil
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

func hasKey(document bson.D, key string) bool {
	for _, element := range document {
		if element.Key == key {
			return true
		}
	}

	return false
}
