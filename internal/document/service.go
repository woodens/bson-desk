package document

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
		filter any,
		limit int64,
	) ([]bson.Raw, error)
}

type FindInput struct {
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	Collection   string `json:"collection"`
	Filter       string `json:"filter"`
	Limit        int64  `json:"limit"`
}

type Page struct {
	Documents []string `json:"documents"`
	Count     int      `json:"count"`
	Limit     int64    `json:"limit"`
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

	filter := bson.D{}
	if rawFilter := strings.TrimSpace(input.Filter); rawFilter != "" {
		if err := bson.UnmarshalExtJSON([]byte(rawFilter), false, &filter); err != nil {
			return Page{}, fmt.Errorf("parse filter: %w", err)
		}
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
		filter,
		limit,
	)
	if err != nil {
		return Page{}, err
	}

	page := Page{
		Documents: make([]string, 0, len(documents)),
		Count:     len(documents),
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
