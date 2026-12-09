# Collection script dumps

Run the exported file with `mongosh --file dump.js` against the intended server
and database. The script uses the shell's current database and the exact source
collection name. No connection settings are stored in the file. Exported
documents and metadata are not sanitized and may themselves contain sensitive
values.

- **Structure:** creates a missing collection and its supported indexes; skips
  an existing collection without modifying or checking its structure.
- **Structure and data:** requires a missing collection, creates the same
  structure, and inserts ordered batches. It does not drop, replace, or update
  existing documents, and does not bypass validation.

Collection UUIDs, the automatically created `_id` index, server-generated
collation versions, and obsolete index namespace and background fields are not
replayed. Atlas Search/Vector Search indexes, sharding and cluster configuration,
users, and roles are outside this single-collection export. Views, time-series
collections, system collections, Queryable Encryption options, and other
unrecognized options fail export rather than generating incomplete structure.
The target server must support the options and index types in the script.

Most BSON values use canonical Extended JSON. Values that cannot round-trip
through JavaScript, including duplicate keys, reordered integer-like keys,
out-of-range dates, and unsupported legacy types, fail export.

Export does not take a point-in-time snapshot. Restore is not transactional:
a later error may leave a newly created collection or some imported documents.
Do not change the source while exporting or write to the target namespace
concurrently with restore.
