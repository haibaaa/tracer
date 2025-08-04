export namespace main {
	
	export class PureTask {
	    CurStreak: number;
	    MaxStreak: number;
	    IsComplete: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PureTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.CurStreak = source["CurStreak"];
	        this.MaxStreak = source["MaxStreak"];
	        this.IsComplete = source["IsComplete"];
	    }
	}

}

