export namespace connection {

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

export namespace document {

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
	export class Page {
	    documents: string[];
	    count: number;
	    skip: number;
	    limit: number;

	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.documents = source["documents"];
	        this.count = source["count"];
	        this.skip = source["skip"];
	        this.limit = source["limit"];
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
	export class UpdateResult {
	    matchedCount: number;
	    modifiedCount: number;

	    static createFrom(source: any = {}) {
	        return new UpdateResult(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.matchedCount = source["matchedCount"];
	        this.modifiedCount = source["modifiedCount"];
	    }
	}

}
