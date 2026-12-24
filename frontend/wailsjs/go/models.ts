export namespace api {
	
	export class AnglesDTO {
	    asc: number;
	    mc: number;
	    dsc: number;
	    ic: number;
	
	    static createFrom(source: any = {}) {
	        return new AnglesDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.asc = source["asc"];
	        this.mc = source["mc"];
	        this.dsc = source["dsc"];
	        this.ic = source["ic"];
	    }
	}
	export class AspectDTO {
	    a: string;
	    b: string;
	    type: string;
	    orb: number;
	    applying: boolean;
	    exact: boolean;
	    separating: boolean;
	    maxOrb: number;
	    perfectionFound: boolean;
	    daysUntilPerfection: number;
	
	    static createFrom(source: any = {}) {
	        return new AspectDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.a = source["a"];
	        this.b = source["b"];
	        this.type = source["type"];
	        this.orb = source["orb"];
	        this.applying = source["applying"];
	        this.exact = source["exact"];
	        this.separating = source["separating"];
	        this.maxOrb = source["maxOrb"];
	        this.perfectionFound = source["perfectionFound"];
	        this.daysUntilPerfection = source["daysUntilPerfection"];
	    }
	}
	export class BodyDTO {
	    id: string;
	    name: string;
	    kind: string;
	    lon: number;
	    sign: number;
	    signDeg: number;
	    signMin: number;
	    house: number;
	    retrograde: boolean;
	    speed: number;
	
	    static createFrom(source: any = {}) {
	        return new BodyDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.lon = source["lon"];
	        this.sign = source["sign"];
	        this.signDeg = source["signDeg"];
	        this.signMin = source["signMin"];
	        this.house = source["house"];
	        this.retrograde = source["retrograde"];
	        this.speed = source["speed"];
	    }
	}
	export class MetaDTO {
	    city: string;
	    cityRussian?: string;
	    latitude: number;
	    longitude: number;
	    timezone: string;
	    localTime: string;
	    utcTime: string;
	    utcOffsetMinutes: number;
	    houseSystem: string;
	    deltaT: number;
	
	    static createFrom(source: any = {}) {
	        return new MetaDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.city = source["city"];
	        this.cityRussian = source["cityRussian"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	        this.timezone = source["timezone"];
	        this.localTime = source["localTime"];
	        this.utcTime = source["utcTime"];
	        this.utcOffsetMinutes = source["utcOffsetMinutes"];
	        this.houseSystem = source["houseSystem"];
	        this.deltaT = source["deltaT"];
	    }
	}
	export class EventDTO {
	    longitude: number;
	    fromSign: number;
	    toSign: number;
	    a: string;
	    b: string;
	    type: string;
	    localTime: string;
	    offsetSeconds: number;
	    orb: number;
	
	    static createFrom(source: any = {}) {
	        return new EventDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.longitude = source["longitude"];
	        this.fromSign = source["fromSign"];
	        this.toSign = source["toSign"];
	        this.a = source["a"];
	        this.b = source["b"];
	        this.type = source["type"];
	        this.localTime = source["localTime"];
	        this.offsetSeconds = source["offsetSeconds"];
	        this.orb = source["orb"];
	    }
	}
	export class ChartDTO {
	    events: EventDTO[];
	    meta: MetaDTO;
	    angles: AnglesDTO;
	    houses: number[];
	    bodies: BodyDTO[];
	    aspects: AspectDTO[];
	    chartAspects: AspectDTO[];
	    sect: string;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new ChartDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.events = this.convertValues(source["events"], EventDTO);
	        this.meta = this.convertValues(source["meta"], MetaDTO);
	        this.angles = this.convertValues(source["angles"], AnglesDTO);
	        this.houses = source["houses"];
	        this.bodies = this.convertValues(source["bodies"], BodyDTO);
	        this.aspects = this.convertValues(source["aspects"], AspectDTO);
	        this.chartAspects = this.convertValues(source["chartAspects"], AspectDTO);
	        this.sect = source["sect"];
	        this.warnings = source["warnings"];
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

export namespace main {
	
	export class AppInfo {
	    licenses: string;
	    name: string;
	    version: string;
	    githubUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.licenses = source["licenses"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.githubUrl = source["githubUrl"];
	    }
	}
	export class AppStatus {
	    ready: boolean;
	    loading: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new AppStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ready = source["ready"];
	        this.loading = source["loading"];
	        this.error = source["error"];
	    }
	}
	export class BuildChartRequest {
	    cityId: string;
	    city: string;
	    date: string;
	    time: string;
	
	    static createFrom(source: any = {}) {
	        return new BuildChartRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cityId = source["cityId"];
	        this.city = source["city"];
	        this.date = source["date"];
	        this.time = source["time"];
	    }
	}
	export class CitySearchResult {
	    id: string;
	    name: string;
	    nameRussian: string;
	    region: string;
	    regionRussian: string;
	    country: string;
	    countryRussian: string;
	    countryCode: string;
	    latitude: number;
	    longitude: number;
	    timezone: string;
	
	    static createFrom(source: any = {}) {
	        return new CitySearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.nameRussian = source["nameRussian"];
	        this.region = source["region"];
	        this.regionRussian = source["regionRussian"];
	        this.country = source["country"];
	        this.countryRussian = source["countryRussian"];
	        this.countryCode = source["countryCode"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	        this.timezone = source["timezone"];
	    }
	}

}

export namespace updater {
	
	export class Status {
	    state: string;
	    current: string;
	    available: string;
	    notes: string;
	    progress: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.current = source["current"];
	        this.available = source["available"];
	        this.notes = source["notes"];
	        this.progress = source["progress"];
	        this.error = source["error"];
	    }
	}

}

