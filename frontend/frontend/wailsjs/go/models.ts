export namespace store {
	
	export class AppInfo {
	    dbPath: string;
	    today: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dbPath = source["dbPath"];
	        this.today = source["today"];
	    }
	}
	export class Assignment {
	    id: string;
	    subjectId: string;
	    subjectName: string;
	    subjectColor: string;
	    title: string;
	    description: string;
	    deadlineDate: string;
	    deadlineTime: string;
	    priority: string;
	    status: string;
	    overdue: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Assignment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.subjectId = source["subjectId"];
	        this.subjectName = source["subjectName"];
	        this.subjectColor = source["subjectColor"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.deadlineDate = source["deadlineDate"];
	        this.deadlineTime = source["deadlineTime"];
	        this.priority = source["priority"];
	        this.status = source["status"];
	        this.overdue = source["overdue"];
	    }
	}
	export class AssignmentInput {
	    id: string;
	    subjectId: string;
	    title: string;
	    description: string;
	    deadlineDate: string;
	    deadlineTime: string;
	    priority: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new AssignmentInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.subjectId = source["subjectId"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.deadlineDate = source["deadlineDate"];
	        this.deadlineTime = source["deadlineTime"];
	        this.priority = source["priority"];
	        this.status = source["status"];
	    }
	}
	export class BudgetInput {
	    categoryId: string;
	    month: string;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new BudgetInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.month = source["month"];
	        this.limit = source["limit"];
	    }
	}
	export class Category {
	    id: string;
	    name: string;
	    kind: string;
	    color: string;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.color = source["color"];
	    }
	}
	export class CategoryInput {
	    name: string;
	    kind: string;
	
	    static createFrom(source: any = {}) {
	        return new CategoryInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.kind = source["kind"];
	    }
	}
	export class Holiday {
	    date: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Holiday(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.name = source["name"];
	    }
	}
	export class SummaryLine {
	    categoryId: string;
	    name: string;
	    kind: string;
	    color: string;
	    amount: number;
	    limit: number;
	    bar: number;
	    warn: boolean;
	    over: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SummaryLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.color = source["color"];
	        this.amount = source["amount"];
	        this.limit = source["limit"];
	        this.bar = source["bar"];
	        this.warn = source["warn"];
	        this.over = source["over"];
	    }
	}
	export class MonthSummary {
	    month: string;
	    income: number;
	    expense: number;
	    balance: number;
	    lines: SummaryLine[];
	
	    static createFrom(source: any = {}) {
	        return new MonthSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.income = source["income"];
	        this.expense = source["expense"];
	        this.balance = source["balance"];
	        this.lines = this.convertValues(source["lines"], SummaryLine);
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
	export class Subject {
	    id: string;
	    name: string;
	    teacher: string;
	    color: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Subject(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.teacher = source["teacher"];
	        this.color = source["color"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class SubjectInput {
	    id: string;
	    name: string;
	    teacher: string;
	    color: string;
	
	    static createFrom(source: any = {}) {
	        return new SubjectInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.teacher = source["teacher"];
	        this.color = source["color"];
	    }
	}
	
	export class TaskInput {
	    id: string;
	    title: string;
	    dueDate: string;
	    dueTime: string;
	    priority: string;
	    recurrence: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.dueDate = source["dueDate"];
	        this.dueTime = source["dueTime"];
	        this.priority = source["priority"];
	        this.recurrence = source["recurrence"];
	    }
	}
	export class TaskItem {
	    id: string;
	    title: string;
	    dueDate: string;
	    dueTime: string;
	    priority: string;
	    recurrence: string;
	    done: boolean;
	    onDate: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.dueDate = source["dueDate"];
	        this.dueTime = source["dueTime"];
	        this.priority = source["priority"];
	        this.recurrence = source["recurrence"];
	        this.done = source["done"];
	        this.onDate = source["onDate"];
	    }
	}
	export class TodayData {
	    date: string;
	    weekday: string;
	    holiday: string;
	    weekend: boolean;
	    tasks: TaskItem[];
	    assignments: Assignment[];
	
	    static createFrom(source: any = {}) {
	        return new TodayData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.weekday = source["weekday"];
	        this.holiday = source["holiday"];
	        this.weekend = source["weekend"];
	        this.tasks = this.convertValues(source["tasks"], TaskItem);
	        this.assignments = this.convertValues(source["assignments"], Assignment);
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
	export class Transaction {
	    id: string;
	    categoryId: string;
	    categoryName: string;
	    kind: string;
	    color: string;
	    amount: number;
	    occurredOn: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new Transaction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.categoryName = source["categoryName"];
	        this.kind = source["kind"];
	        this.color = source["color"];
	        this.amount = source["amount"];
	        this.occurredOn = source["occurredOn"];
	        this.note = source["note"];
	    }
	}
	export class TransactionInput {
	    id: string;
	    categoryId: string;
	    amount: number;
	    occurredOn: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new TransactionInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.amount = source["amount"];
	        this.occurredOn = source["occurredOn"];
	        this.note = source["note"];
	    }
	}

}

