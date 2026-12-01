import { catchError, Observable, throwError } from "rxjs";
import { Log } from "../generated/models/log";
import { Injectable } from "@angular/core";
import { HttpClient, HttpResponse, HttpErrorResponse} from "@angular/common/http";

@Injectable({

    providedIn:'root', 

})
export class LogService{

    constructor(private http:HttpClient){}

    getLogs():Observable<Log[]>{

        return this.http.get<Log[]>("http://192.168.4.1:8080/logs").pipe(
            catchError((err:HttpErrorResponse) => this.handleError(err)));
    } 

    private handleError(error:HttpErrorResponse):Observable<never>{

        return throwError(() => error); 

    }
}