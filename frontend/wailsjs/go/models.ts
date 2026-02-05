export namespace common {
	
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

}

export namespace transaction_statistics {
	
	export class StatisticsItem {
	    email?: string;
	    type: string;
	    amountRange: string;
	    count: number;
	    totalAmount: number;
	
	    static createFrom(source: any = {}) {
	        return new StatisticsItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.type = source["type"];
	        this.amountRange = source["amountRange"];
	        this.count = source["count"];
	        this.totalAmount = source["totalAmount"];
	    }
	}
	export class CalculateTransactionStatisticsResult {
	    message: string;
	    logs: string[];
	    results: StatisticsItem[];
	    resultsByMonth?: Record<string, Array<StatisticsItem>>;
	
	    static createFrom(source: any = {}) {
	        return new CalculateTransactionStatisticsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.message = source["message"];
	        this.logs = source["logs"];
	        this.results = this.convertValues(source["results"], StatisticsItem);
	        this.resultsByMonth = this.convertValues(source["resultsByMonth"], Array<StatisticsItem>, true);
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

