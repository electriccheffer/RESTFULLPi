import { Component } from '@angular/core';
import { Observable, of } from 'rxjs';
import { StartStatus } from '../../generated/models';
import { SessionStartService } from '../../services/session-start.service';
import { RefreshLogsService } from '../../services/refresh.service';

@Component({
  selector: 'app-session-start',
  imports: [],
  templateUrl: './session-start.html',
  styleUrl: './session-start.css',
})
export class SessionStart {

  startStatus?:StartStatus; 
  errorMessage?:string; 

  constructor(private startSessionService:SessionStartService, 
               private logRefresh:RefreshLogsService){}

  ngOnInit():void{

    

  }

  startLogging():void{
    this.startStatus = undefined;
    this.errorMessage = undefined; 
    this.startSessionService.startSession().subscribe({
      next:(data)=>{
        this.startStatus = data;
        this.logRefresh.triggerRefresh(); 
      },
      error: (err) => {
        this.errorMessage = err.statusText;
        this.logRefresh.triggerRefresh(); 
      }

    });
    

  }
}
