export namespace connection {
	
	export class SaveConnectionInput {
	    id?: string;
	    name: string;
	    uri: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveConnectionInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.uri = source["uri"];
	    }
	}
	export class SavedConnection {
	    id: string;
	    name: string;
	    redactedUri: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new SavedConnection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.redactedUri = source["redactedUri"];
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
	        this.limit = source["limit"];
	    }
	}
	export class Page {
	    documents: string[];
	    count: number;
	    limit: number;

	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.documents = source["documents"];
	        this.count = source["count"];
	        this.limit = source["limit"];
	    }
	}

}
