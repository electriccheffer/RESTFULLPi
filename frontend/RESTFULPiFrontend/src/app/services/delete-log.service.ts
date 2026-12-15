import { Injectable } from "@angular/core";
import { catchError, Observable, throwError } from "rxjs";
import { DeleteStatus } from "../generated/models/delete-status";
import { HttpClient, HttpErrorResponse } from "@angular/common/http";

export abstract class DeleteLogService{

    abstract deleteLog(id:string):Observable<DeleteStatus>

}


@Injectable({
    providedIn:"root",
})
export class DeleteService extends DeleteLogService{

    private url:string = "http://192.168.4.1:8080/logs/sessions/"; 

    constructor(private http:HttpClient){
        super(); 
    }

    override deleteLog(id: string): Observable<DeleteStatus> {
        let request:string = this.url + id; 
        return this.http.delete<DeleteStatus>(request,{}).pipe(
            catchError((error:HttpErrorResponse) => {
                return throwError(() => error);  
            })
        );
    }

}