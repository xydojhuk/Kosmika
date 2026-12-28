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
	export class ChartRequest {
	    cityId: string;
	    city: string;
	    date: string;
	    time: string;
	
	    static createFrom(source: any = {}) {
	        return new ChartRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cityId = source["cityId"];
	        this.city = source["city"];
	        this.date = source["date"];
	        this.time = source["time"];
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
	export class TransitStatus {
	    progress: number;
	    calendar?: transits.Calendar;
	    error: string;
	    cacheWarning: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TransitStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.progress = source["progress"];
	        this.calendar = this.convertValues(source["calendar"], transits.Calendar);
	        this.error = source["error"];
	        this.cacheWarning = source["cacheWarning"];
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

export namespace storage {
	
	export class ChartSummary {
	    id: string;
	    name: string;
	    savedAt: string;
	    request: api.ChartRequest;
	
	    static createFrom(source: any = {}) {
	        return new ChartSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.savedAt = source["savedAt"];
	        this.request = this.convertValues(source["request"], api.ChartRequest);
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

export namespace transits {
	
	export class Pass {
	    id: string;
	    at: number;
	    longitude: number;
	    motion: string;
	    number: number;
	    total: number;
	    group: string;
	
	    static createFrom(source: any = {}) {
	        return new Pass(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.at = source["at"];
	        this.longitude = source["longitude"];
	        this.motion = source["motion"];
	        this.number = source["number"];
	        this.total = source["total"];
	        this.group = source["group"];
	    }
	}
	export class Position {
	    id: string;
	    longitude: number;
	    sign: number;
	    house: number;
	
	    static createFrom(source: any = {}) {
	        return new Position(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.longitude = source["longitude"];
	        this.sign = source["sign"];
	        this.house = source["house"];
	    }
	}
	export class Interval {
	    id: string;
	    planet: string;
	    natal: Position;
	    aspect: string;
	    angle: number;
	    orb: number;
	    start?: number;
	    end?: number;
	    passes: Pass[];
	
	    static createFrom(source: any = {}) {
	        return new Interval(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.planet = source["planet"];
	        this.natal = this.convertValues(source["natal"], Position);
	        this.aspect = source["aspect"];
	        this.angle = source["angle"];
	        this.orb = source["orb"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.passes = this.convertValues(source["passes"], Pass);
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
	export class Calendar {
	    months: number[];
	    intervals: Interval[];
	
	    static createFrom(source: any = {}) {
	        return new Calendar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.months = source["months"];
	        this.intervals = this.convertValues(source["intervals"], Interval);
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
	
	
	
	export class Profile {
	    id: string;
	    name: string;
	    date: string;
	    time: string;
	    city: string;
	    latitude: number;
	    longitude: number;
	    timezone: string;
	    calendarZone: string;
	    houseSystem: string;
	    fold: string;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.date = source["date"];
	        this.time = source["time"];
	        this.city = source["city"];
	        this.latitude = source["latitude"];
	        this.longitude = source["longitude"];
	        this.timezone = source["timezone"];
	        this.calendarZone = source["calendarZone"];
	        this.houseSystem = source["houseSystem"];
	        this.fold = source["fold"];
	    }
	}
	export class Request {
	    profile: Profile;
	    year: number;
	    orbs: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new Request(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = this.convertValues(source["profile"], Profile);
	        this.year = source["year"];
	        this.orbs = source["orbs"];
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

