import { Injectable } from "@angular/core";
import { Observable } from "rxjs";
import { DeleteStatus } from "../generated/models/delete-status";

export abstract class DeleteLogService{

    abstract deleteLog(id:string):Observable<DeleteStatus>

}