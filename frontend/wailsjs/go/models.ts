export namespace tool {
	
	export class CalculateExchangeRateResult {
	    message: string;
	    logs: string[];
	
	    static createFrom(source: any = {}) {
	        return new CalculateExchangeRateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.message = source["message"];
	        this.logs = source["logs"];
	    }
	}
	export class FileData {
	    headers: string[];
	    rows: string[][];
	
	    static createFrom(source: any = {}) {
	        return new FileData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	    }
	}
	export class JoinResult {
	    headers: string[];
	    rows: string[][];
	
	    static createFrom(source: any = {}) {
	        return new JoinResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	    }
	}

}

