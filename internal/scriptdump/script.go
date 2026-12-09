package scriptdump

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	batchDocuments = 100
	batchBytes     = 4 * 1024 * 1024
)

var errWriteScript = errors.New("cannot write temporary dump file")

func writeDump(ctx context.Context, coll *mongo.Collection, w *bufio.Writer, result *Result) error {
	collectionOptions, indexes, err := readStructure(ctx, coll)
	if err != nil {
		return err
	}
	create, err := ejsonExpression(collectionOptions)
	if err != nil {
		return err
	}
	ifExists := `print("BSON Desk: target collection already exists; skipped structure restore.");`
	if result.IncludesData {
		ifExists = `throw new Error("BSON Desk: target collection already exists; data restore requires a new collection.");`
	}
	const header = `// BSON Desk single-collection dump. Run with mongosh against the intended server and database.
{
  const targetDB = db;
  const targetName = %s;
  if (targetDB.getCollectionInfos({ name: targetName }, true).length) {
    %s
  } else {
    const created = targetDB.runCommand({ create: targetName, ...%s });
    if (!created.ok || created.writeConcernError) throw new Error("BSON Desk: collection creation was not acknowledged.");
`
	if _, err := fmt.Fprintf(w, header, jsString(coll.Name()), ifExists, create); err != nil {
		return errWriteScript
	}
	if len(indexes) != 0 {
		if _, err := w.WriteString("    const indexed = targetDB.runCommand({ createIndexes: targetName, indexes: [\n"); err != nil {
			return errWriteScript
		}
		for _, index := range indexes {
			spec, err := ejsonExpression(index)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "      %s,\n", spec); err != nil {
				return errWriteScript
			}
		}
		if _, err := w.WriteString("    ] });\n    if (!indexed.ok || indexed.writeConcernError) throw new Error(\"BSON Desk: index creation was not acknowledged.\");\n"); err != nil {
			return errWriteScript
		}
	}
	result.Indexes = len(indexes)
	if result.IncludesData {
		if err := writeDocuments(ctx, coll, w, result); err != nil {
			return err
		}
	}
	if _, err := w.WriteString("  }\n}\n"); err != nil {
		return errWriteScript
	}
	return nil
}

func writeDocuments(ctx context.Context, coll *mongo.Collection, w *bufio.Writer, result *Result) error {
	cursor, err := coll.Find(ctx, bson.D{}, options.Find().SetBatchSize(batchDocuments))
	if err != nil {
		return readError(ctx, "cannot read source documents for dump")
	}
	defer closeCursor(cursor)

	n, size := 0, 0
	closeBatch := func() error {
		const end = `      ], ordered: true, writeConcern: { w: "majority" } });
      const failure = inserted.writeErrors?.[0] || inserted.writeConcernError;
      if (!inserted.ok || failure) {
        throw new Error("BSON Desk: insert batch failed" +
          (failure?.code ? " (code " + failure.code + ")" : "") + "; restore may be partial.");
      }
    }
`
		if _, err := w.WriteString(end); err != nil {
			return errWriteScript
		}
		n, size = 0, 0
		return nil
	}
	for ctx.Err() == nil && cursor.Next(ctx) {
		raw := cursor.Current
		if n != 0 && (n == batchDocuments || size+len(raw) > batchBytes) {
			if err := closeBatch(); err != nil {
				return err
			}
		}
		if n == 0 {
			// The insert command preserves a null _id instead of generating a client-side ObjectId.
			if _, err := w.WriteString("    {\n      const inserted = targetDB.runCommand({ insert: targetName, documents: [\n"); err != nil {
				return errWriteScript
			}
		}
		doc, err := ejsonExpression(raw)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "        %s,\n", doc); err != nil {
			return errWriteScript
		}
		n++
		size += len(raw)
		result.Documents++
	}
	if ctx.Err() != nil || cursor.Err() != nil {
		return readError(ctx, "cannot finish reading source documents for dump")
	}
	if n != 0 {
		return closeBatch()
	}
	return nil
}

func jsString(s string) string {
	out, _ := json.Marshal(s)
	return string(out)
}

func readError(ctx context.Context, message string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New(message)
}

func closeCursor(cursor *mongo.Cursor) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = cursor.Close(ctx)
}
