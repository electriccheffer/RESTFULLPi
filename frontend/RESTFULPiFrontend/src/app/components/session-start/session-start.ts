import { Component, signal } from '@angular/core';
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
  errorMessage = signal<string | null>(null);  

  constructor(private startSessionService:SessionStartService, 
               private logRefresh:RefreshLogsService){}

  ngOnInit():void{

    

  }

  startLogging():void{
    this.startStatus = undefined;
    this.startSessionService.startSession().subscribe({
      next:(data)=>{
        this.startStatus = data;
        this.logRefresh.triggerRefresh();
        this.errorMessage.set(null);
      },
      error: (err) => {
        this.errorMessage.set(err?.statusText);
        this.logRefresh.triggerRefresh(); 
      }

    });
    

  }
}
