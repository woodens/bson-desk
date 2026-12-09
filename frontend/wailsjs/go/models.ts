export namespace connection {

	export class IndexInfo {
	    name: string;
	    keys: string;
	    unique: boolean;
	    sparse: boolean;
	    expireAfterSeconds?: number;

	    static createFrom(source: any = {}) {
	        return new IndexInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.keys = source["keys"];
	        this.unique = source["unique"];
	        this.sparse = source["sparse"];
	        this.expireAfterSeconds = source["expireAfterSeconds"];
	    }
	}
	export class SaveConnectionInput {
	    id?: string;
	    name: string;
	    uri: string;
	    username?: string;
	    password?: string;
	    authenticationDatabase?: string;
	    clearPassword?: boolean;

	    static createFrom(source: any = {}) {
	        return new SaveConnectionInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.uri = source["uri"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.authenticationDatabase = source["authenticationDatabase"];
	        this.clearPassword = source["clearPassword"];
	    }
	}
	export class SavedConnection {
	    id: string;
	    name: string;
	    uri: string;
	    username?: string;
	    authenticationDatabase?: string;
	    hasPassword: boolean;
	    createdAt: string;
	    updatedAt: string;

	    static createFrom(source: any = {}) {
	        return new SavedConnection(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.uri = source["uri"];
	        this.username = source["username"];
	        this.authenticationDatabase = source["authenticationDatabase"];
	        this.hasPassword = source["hasPassword"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}

}

export namespace dbtools {

	export class Options {
	    tool: string;
	    database: string;
	    collection: string;
	    sourceDatabase: string;
	    format: string;
	    fields: string;
	    drop: boolean;

	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tool = source["tool"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.sourceDatabase = source["sourceDatabase"];
	        this.format = source["format"];
	        this.fields = source["fields"];
	        this.drop = source["drop"];
	    }
	}
	export class Preview {
	    filename: string;
	    digest: string;
	    phrase: string;
	    output: string;
	    bytes: number;

	    static createFrom(source: any = {}) {
	        return new Preview(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filename = source["filename"];
	        this.digest = source["digest"];
	        this.phrase = source["phrase"];
	        this.output = source["output"];
	        this.bytes = source["bytes"];
	    }
	}
	export class Result {
	    output: string;
	    canceled: boolean;
	    exitCode: number;

	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.output = source["output"];
	        this.canceled = source["canceled"];
	        this.exitCode = source["exitCode"];
	    }
	}

}

export namespace document {

	export class DeleteInput {
	    connectionId: string;
	    database: string;
	    collection: string;
	    identity: string;

	    static createFrom(source: any = {}) {
	        return new DeleteInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.identity = source["identity"];
	    }
	}
	export class DeleteResult {
	    deletedCount: number;

	    static createFrom(source: any = {}) {
	        return new DeleteResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.deletedCount = source["deletedCount"];
	    }
	}
	export class DocumentResult {
	    identity: string;
	    document: string;

	    static createFrom(source: any = {}) {
	        return new DocumentResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.identity = source["identity"];
	        this.document = source["document"];
	    }
	}
	export class DocumentRow {
	    identity: string;
	    document: string;

	    static createFrom(source: any = {}) {
	        return new DocumentRow(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.identity = source["identity"];
	        this.document = source["document"];
	    }
	}
	export class FindInput {
	    connectionId: string;
	    database: string;
	    collection: string;
	    filter: string;
	    sort: string;
	    projection: string;
	    skip: number;
	    limit: number;

	    static createFrom(source: any = {}) {
	        return new FindInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.filter = source["filter"];
	        this.sort = source["sort"];
	        this.projection = source["projection"];
	        this.skip = source["skip"];
	        this.limit = source["limit"];
	    }
	}
	export class GetInput {
	    connectionId: string;
	    database: string;
	    collection: string;
	    identity: string;

	    static createFrom(source: any = {}) {
	        return new GetInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.identity = source["identity"];
	    }
	}
	export class IndexInput {
	    connectionId: string;
	    database: string;
	    collection: string;

	    static createFrom(source: any = {}) {
	        return new IndexInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	    }
	}
	export class InsertInput {
	    connectionId: string;
	    database: string;
	    collection: string;
	    document: string;

	    static createFrom(source: any = {}) {
	        return new InsertInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.document = source["document"];
	    }
	}
	export class InsertResult {
	    identity: string;

	    static createFrom(source: any = {}) {
	        return new InsertResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.identity = source["identity"];
	    }
	}
	export class Page {
	    documents: DocumentRow[];
	    count: number;
	    total: number;
	    skip: number;
	    limit: number;

	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.documents = this.convertValues(source["documents"], DocumentRow);
	        this.count = source["count"];
	        this.total = source["total"];
	        this.skip = source["skip"];
	        this.limit = source["limit"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ReplaceInput {
	    connectionId: string;
	    database: string;
	    collection: string;
	    identity: string;
	    replacement: string;

	    static createFrom(source: any = {}) {
	        return new ReplaceInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.identity = source["identity"];
	        this.replacement = source["replacement"];
	    }
	}
	export class ReplaceResult {
	    matchedCount: number;
	    modifiedCount: number;

	    static createFrom(source: any = {}) {
	        return new ReplaceResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.matchedCount = source["matchedCount"];
	        this.modifiedCount = source["modifiedCount"];
	    }
	}
	export class UpdateInput {
	    connectionId: string;
	    database: string;
	    collection: string;
	    filter: string;
	    replacement: string;

	    static createFrom(source: any = {}) {
	        return new UpdateInput(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.filter = source["filter"];
	        this.replacement = source["replacement"];
	    }
	}

}

export namespace history {

	export class Entry {
	    id: string;
	    connectionId: string;
	    database: string;
	    collection: string;
	    filter: string;
	    sort: string;
	    projection: string;
	    skip: number;
	    limit: number;
	    executedAt: string;
	    durationMilliseconds: number;
	    resultCount: number;
	    total: number;

	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	        this.filter = source["filter"];
	        this.sort = source["sort"];
	        this.projection = source["projection"];
	        this.skip = source["skip"];
	        this.limit = source["limit"];
	        this.executedAt = source["executedAt"];
	        this.durationMilliseconds = source["durationMilliseconds"];
	        this.resultCount = source["resultCount"];
	        this.total = source["total"];
	    }
	}

}

export namespace main {

	export class ImportFilePreview {
	    id: string;
	    filename: string;
	    format: string;
	    total: number;
	    sample: string[];
	    phrase: string;

	    static createFrom(source: any = {}) {
	        return new ImportFilePreview(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.filename = source["filename"];
	        this.format = source["format"];
	        this.total = source["total"];
	        this.sample = source["sample"];
	        this.phrase = source["phrase"];
	    }
	}
	export class ScriptDumpOutcome {
	    filename: string;
	    documents: number;
	    indexes: number;
	    canceled: boolean;

	    static createFrom(source: any = {}) {
	        return new ScriptDumpOutcome(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filename = source["filename"];
	        this.documents = source["documents"];
	        this.indexes = source["indexes"];
	        this.canceled = source["canceled"];
	    }
	}
	export class ScriptFileOutcome {
	    result: scripts.Result;
	    error: string;

	    static createFrom(source: any = {}) {
	        return new ScriptFileOutcome(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.result = this.convertValues(source["result"], scripts.Result);
	        this.error = source["error"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ScriptFilePreview {
	    id: string;
	    plan: scripts.Plan;

	    static createFrom(source: any = {}) {
	        return new ScriptFilePreview(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.plan = this.convertValues(source["plan"], scripts.Plan);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ToolFileOutcome {
	    filename: string;
	    result: dbtools.Result;
	    error: string;

	    static createFrom(source: any = {}) {
	        return new ToolFileOutcome(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filename = source["filename"];
	        this.result = this.convertValues(source["result"], dbtools.Result);
	        this.error = source["error"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ToolFilePreview {
	    id: string;
	    preview: dbtools.Preview;

	    static createFrom(source: any = {}) {
	        return new ToolFilePreview(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.preview = this.convertValues(source["preview"], dbtools.Preview);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TransferOutcome {
	    progress: transfer.Progress;
	    filename: string;
	    canceled: boolean;
	    committed: boolean;
	    error: string;

	    static createFrom(source: any = {}) {
	        return new TransferOutcome(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.progress = this.convertValues(source["progress"], transfer.Progress);
	        this.filename = source["filename"];
	        this.canceled = source["canceled"];
	        this.committed = source["committed"];
	        this.error = source["error"];
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace scripts {

	export class Step {
	    line: number;
	    source: string;
	    warnings: string[];

	    static createFrom(source: any = {}) {
	        return new Step(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.line = source["line"];
	        this.source = source["source"];
	        this.warnings = source["warnings"];
	    }
	}
	export class Plan {
	    filename: string;
	    digest: string;
	    phrase: string;
	    source: string;
	    steps: Step[];

	    static createFrom(source: any = {}) {
	        return new Plan(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filename = source["filename"];
	        this.digest = source["digest"];
	        this.phrase = source["phrase"];
	        this.source = source["source"];
	        this.steps = this.convertValues(source["steps"], Step);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Result {
	    exitCode: number;
	    canceled: boolean;
	    stepsCompleted: number;
	    output: string;

	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exitCode = source["exitCode"];
	        this.canceled = source["canceled"];
	        this.stepsCompleted = source["stepsCompleted"];
	        this.output = source["output"];
	    }
	}

}

export namespace transfer {

	export class ExportOptions {
	    scope: string;
	    format: string;
	    filter: string;
	    sort: string;
	    projection: string;
	    identities: string[];
	    allowFields: string[];
	    denyFields: string[];

	    static createFrom(source: any = {}) {
	        return new ExportOptions(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scope = source["scope"];
	        this.format = source["format"];
	        this.filter = source["filter"];
	        this.sort = source["sort"];
	        this.projection = source["projection"];
	        this.identities = source["identities"];
	        this.allowFields = source["allowFields"];
	        this.denyFields = source["denyFields"];
	    }
	}
	export class ImportOptions {
	    strategy: string;

	    static createFrom(source: any = {}) {
	        return new ImportOptions(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.strategy = source["strategy"];
	    }
	}
	export class Progress {
	    total: number;
	    processed: number;
	    inserted: number;
	    replaced: number;
	    skipped: number;
	    failed: number;
	    unknown: number;
	    written: number;

	    static createFrom(source: any = {}) {
	        return new Progress(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.processed = source["processed"];
	        this.inserted = source["inserted"];
	        this.replaced = source["replaced"];
	        this.skipped = source["skipped"];
	        this.failed = source["failed"];
	        this.unknown = source["unknown"];
	        this.written = source["written"];
	    }
	}
	export class Target {
	    connectionId: string;
	    database: string;
	    collection: string;

	    static createFrom(source: any = {}) {
	        return new Target(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connectionId = source["connectionId"];
	        this.database = source["database"];
	        this.collection = source["collection"];
	    }
	}

}
