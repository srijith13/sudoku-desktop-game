export namespace main {
	
	export class GameState {
	    grid: number[][];
	    fixed: boolean[][];
	    level: string;
	
	    static createFrom(source: any = {}) {
	        return new GameState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.grid = source["grid"];
	        this.fixed = source["fixed"];
	        this.level = source["level"];
	    }
	}

}

