export namespace main {
	
	export class ExamDTO {
	    id: number;
	    title: string;
	    targetDate: string;
	    isActive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ExamDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.targetDate = source["targetDate"];
	        this.isActive = source["isActive"];
	    }
	}
	export class Task {
	    id: string;
	    examId: number;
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
	        this.examId = source["examId"];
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
	    examId: number;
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
	        this.examId = source["examId"];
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
	    email: string;
	
	    static createFrom(source: any = {}) {
	        return new UserDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.email = source["email"];
	    }
	}

}

