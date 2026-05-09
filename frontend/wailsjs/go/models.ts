export namespace main {
	
	export class StudentSummary {
	    id: number;
	    name: string;
	    email: string;
	    examName: string;
	    examDate: string;
	    weeklyRate: number;
	    totalRate: number;
	
	    static createFrom(source: any = {}) {
	        return new StudentSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.email = source["email"];
	        this.examName = source["examName"];
	        this.examDate = source["examDate"];
	        this.weeklyRate = source["weeklyRate"];
	        this.totalRate = source["totalRate"];
	    }
	}
	export class Task {
	    id: string;
	    userId: number;
	    weekStart: string;
	    day: number;
	    subject: string;
	    topic: string;
	    goal: string;
	    keyword: string;
	    minutes: number;
	    done: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userId = source["userId"];
	        this.weekStart = source["weekStart"];
	        this.day = source["day"];
	        this.subject = source["subject"];
	        this.topic = source["topic"];
	        this.goal = source["goal"];
	        this.keyword = source["keyword"];
	        this.minutes = source["minutes"];
	        this.done = source["done"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class TaskInput {
	    weekStart: string;
	    day: number;
	    subject: string;
	    topic: string;
	    goal: string;
	    keyword: string;
	    minutes: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.weekStart = source["weekStart"];
	        this.day = source["day"];
	        this.subject = source["subject"];
	        this.topic = source["topic"];
	        this.goal = source["goal"];
	        this.keyword = source["keyword"];
	        this.minutes = source["minutes"];
	    }
	}
	export class UserDTO {
	    id: number;
	    name: string;
	    email: string;
	    role: string;
	    examName: string;
	    examDate: string;
	
	    static createFrom(source: any = {}) {
	        return new UserDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.email = source["email"];
	        this.role = source["role"];
	        this.examName = source["examName"];
	        this.examDate = source["examDate"];
	    }
	}
	export class UserSettings {
	    examName: string;
	    examDate: string;
	
	    static createFrom(source: any = {}) {
	        return new UserSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.examName = source["examName"];
	        this.examDate = source["examDate"];
	    }
	}

}

