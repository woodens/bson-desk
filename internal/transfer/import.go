package transfer

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Import requires the original server-side preview. onProgress is synchronous
// and is called once after each record's outcome is known or classified unknown.
func (service *Service) Import(ctx context.Context, target Target, path string, preview ImportPreview, opts ImportOptions, onProgress func(Progress)) (result ImportResult, err error) {
	defer func() { result.Canceled = isCanceled(err) }()
	if preview.seal == nil || preview.seal.target != target || preview.seal.path != path {
		return result, errors.New("import requires a preflight for this target and file")
	}
	result.Total = preview.seal.total
	switch opts.Strategy {
	case ImportSkip, ImportReplace, ImportRegenerate:
	default:
		return result, errors.New("invalid import strategy")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	collection, err := service.collection(target)
	if err != nil {
		return result, err
	}
	snapshot, cleanup, err := importSnapshot(ctx, path, preview.seal.digest)
	if err != nil {
		return result, err
	}
	defer cleanup()
	if result.Total == 0 {
		return result, nil
	}
	_, err = scanImport(ctx, snapshot, func(doc bson.D, _ bson.Raw) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		result.Processed++
		err := writeImportRecord(ctx, collection, doc, opts.Strategy, &result.Progress)
		if onProgress != nil {
			onProgress(result.Progress)
		}
		if err != nil {
			return fmt.Errorf("import record %d: %w", result.Processed, err)
		}
		return nil
	})
	if isCanceled(err) && result.Processed == result.Total && result.Failed == 0 && result.Unknown == 0 {
		err = nil // The last acknowledged record completed the verified file.
	}
	return result, err
}

func writeImportRecord(ctx context.Context, collection *mongo.Collection, doc bson.D, strategy ImportStrategy, result *Progress) error {
	var err error
	idIndex := -1
	for i, field := range doc {
		if field.Key == "_id" {
			idIndex = i
			break
		}
	}
	if strategy == ImportReplace && idIndex >= 0 {
		var update *mongo.UpdateResult
		update, err = collection.ReplaceOne(ctx, equalID(doc[idIndex].Value), doc,
			options.Replace().SetUpsert(true).SetCollation(&options.Collation{Locale: "simple"}))
		if err == nil && update.Acknowledged {
			switch {
			case update.UpsertedCount == 1:
				result.Inserted++
				return nil
			case update.MatchedCount == 1:
				result.Replaced++
				return nil
			}
		}
	} else {
		if strategy == ImportRegenerate {
			if idIndex < 0 {
				doc = append(doc, bson.E{Key: "_id", Value: bson.NewObjectID()})
			} else {
				doc[idIndex].Value = bson.NewObjectID()
			}
		}
		var insert *mongo.InsertOneResult
		insert, err = collection.InsertOne(ctx, doc)
		if err == nil && insert.Acknowledged {
			result.Inserted++
			return nil
		}
	}
	if strategy == ImportSkip && isDuplicateID(err) {
		result.Skipped++
		return nil
	}
	if definitiveWriteFailure(err) {
		result.Failed++
		if mongo.IsDuplicateKeyError(err) {
			return errors.New("duplicate key was not skipped")
		}
		if errors.Is(err, mongo.ErrClientDisconnected) {
			return errors.New("transfer connection was disconnected")
		}
		return errors.New("MongoDB rejected the write")
	}
	result.Unknown++
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.New("MongoDB did not confirm the write outcome")
}

func definitiveWriteFailure(err error) bool {
	var write mongo.WriteException
	if errors.As(err, &write) {
		return len(write.WriteErrors) != 0 || write.HasErrorLabel("NoWritesPerformed")
	}
	var server mongo.CommandError
	if errors.As(err, &server) {
		return server.HasErrorLabel("NoWritesPerformed") ||
			(server.Code != 0 && !mongo.IsNetworkError(err) && !mongo.IsTimeout(err))
	}
	return errors.Is(err, mongo.ErrClientDisconnected)
}

func isDuplicateID(err error) bool {
	var write mongo.WriteException
	if !mongo.IsDuplicateKeyError(err) || !errors.As(err, &write) || write.WriteConcernError != nil || len(write.WriteErrors) != 1 {
		return false
	}
	pattern, ok := write.WriteErrors[0].Raw.Lookup("keyPattern").DocumentOK()
	if !ok {
		return false
	}
	keys, err := pattern.Elements()
	return err == nil && len(keys) == 1 && keys[0].Key() == "_id"
}
