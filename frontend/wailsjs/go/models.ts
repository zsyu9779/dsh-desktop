export namespace main {
	
	export class accountStatus {
	    state: string;
	    accountID?: string;
	    hostID?: string;
	    message: string;
	    retryable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new accountStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.accountID = source["accountID"];
	        this.hostID = source["hostID"];
	        this.message = source["message"];
	        this.retryable = source["retryable"];
	    }
	}
	export class appUpdateInfo {
	    current: string;
	    latest: string;
	    hasUpdate: boolean;
	    releaseUrl?: string;
	    error?: string;

	    static createFrom(source: any = {}) {
	        return new appUpdateInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.hasUpdate = source["hasUpdate"];
	        this.releaseUrl = source["releaseUrl"];
	        this.error = source["error"];
	    }
	}
	export class deviceActivity {
	    deviceId: string;
	    name: string;
	    transport: string;
	    // Go type: time
	    lastActive: any;
	
	    static createFrom(source: any = {}) {
	        return new deviceActivity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.deviceId = source["deviceId"];
	        this.name = source["name"];
	        this.transport = source["transport"];
	        this.lastActive = this.convertValues(source["lastActive"], null);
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
	export class deviceIdentity {
	    deviceId: string;
	    name: string;
	    publicKeyFp: string;
	    // Go type: time
	    issuedAt: any;
	    // Go type: time
	    lastActive: any;
	
	    static createFrom(source: any = {}) {
	        return new deviceIdentity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.deviceId = source["deviceId"];
	        this.name = source["name"];
	        this.publicKeyFp = source["publicKeyFp"];
	        this.issuedAt = this.convertValues(source["issuedAt"], null);
	        this.lastActive = this.convertValues(source["lastActive"], null);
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
	export class dshUpdateInfo {
	    current: string;
	    latest: string;
	    hasUpdate: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new dshUpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.hasUpdate = source["hasUpdate"];
	        this.error = source["error"];
	    }
	}
	export class entitlementStatus {
	    state: string;
	    accountID?: string;
	    message: string;
	    // Go type: time
	    expiresAt?: any;
	    relayAllowed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new entitlementStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.accountID = source["accountID"];
	        this.message = source["message"];
	        this.expiresAt = this.convertValues(source["expiresAt"], null);
	        this.relayAllowed = source["relayAllowed"];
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
	export class pairedDevice {
	    pairingID: string;
	    deviceID: string;
	    lanDeviceID?: string;
	    name: string;
	    deviceIdentityPublicKey?: number[];
	    // Go type: time
	    pairedAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new pairedDevice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pairingID = source["pairingID"];
	        this.deviceID = source["deviceID"];
	        this.lanDeviceID = source["lanDeviceID"];
	        this.name = source["name"];
	        this.deviceIdentityPublicKey = source["deviceIdentityPublicKey"];
	        this.pairedAt = this.convertValues(source["pairedAt"], null);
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
	export class relayStatus {
	    state: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new relayStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.message = source["message"];
	    }
	}
	export class remoteSetupStatus {
	    state: string;
	    challengeID?: string;
	    // Go type: time
	    expiresAt?: any;
	    qrPayload?: string;
	    qr?: string;
	    devices: pairedDevice[];
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new remoteSetupStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.challengeID = source["challengeID"];
	        this.expiresAt = this.convertValues(source["expiresAt"], null);
	        this.qrPayload = source["qrPayload"];
	        this.qr = source["qr"];
	        this.devices = this.convertValues(source["devices"], pairedDevice);
	        this.message = source["message"];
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
	export class remoteStatus {
	    enabled: boolean;
	    allowPrivileged: boolean;
	    url: string;
	    pairingCode: string;
	    hostPublicKey: string;
	    certFingerprint: string;
	    qr: string;
	    port: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new remoteStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.allowPrivileged = source["allowPrivileged"];
	        this.url = source["url"];
	        this.pairingCode = source["pairingCode"];
	        this.hostPublicKey = source["hostPublicKey"];
	        this.certFingerprint = source["certFingerprint"];
	        this.qr = source["qr"];
	        this.port = source["port"];
	        this.message = source["message"];
	    }
	}
	export class status {
	    state: string;
	    url: string;
	    port: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.url = source["url"];
	        this.port = source["port"];
	        this.message = source["message"];
	    }
	}

}

