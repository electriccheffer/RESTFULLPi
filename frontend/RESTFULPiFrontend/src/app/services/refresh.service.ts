import { Injectable } from "@angular/core";
import { Observable, Subject } from "rxjs";

export abstract class RefreshService{

    abstract triggerRefresh():void;

}
@Injectable({providedIn:'root'})
export class RefreshLogsService extends RefreshService{

    private readonly refreshSubject = new Subject<void>(); 
    readonly refresh$:Observable<void> = this.refreshSubject.asObservable();

    override triggerRefresh(): void {
        this.refreshSubject.next(); 
    }

}