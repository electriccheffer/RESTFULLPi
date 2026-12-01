import { ChangeDetectionStrategy, Component, OnDestroy, signal } from '@angular/core';
import { Log } from '../../generated/models/log';
import { LogService } from '../../services/log.service';
import { CommonModule } from '@angular/common';
import { single, startWith, Subject, switchMap, takeUntil } from 'rxjs';
import { SessionStartService } from '../../services/session-start.service';
import { SessionStop } from '../session-stop/session-stop';
import {RestartService } from '../../services/session-restart.service';
import { RefreshLogsService } from '../../services/refresh.service';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';

@Component({
  selector: 'app-logs',
  imports: [CommonModule, SessionStop],
  templateUrl: './logs.html',
  styleUrl: './logs.css',
  
})
export class Logs implements OnDestroy {

  logs = signal<Log[]>([]); 
  
  private readonly destroy$ = new Subject<void>(); 
  errorMessage = signal<string | null>(null); 

  constructor(private logService:LogService,
              private sessionStartService:SessionStartService,
              private refreshLogsService:RefreshLogsService){}

  ngOnInit():void{

    this.sessionStartService.sessionStarted$.pipe(takeUntil(this.destroy$)).    
      subscribe(() => {
        this.getLogs();
      });
    this.refreshLogsService.refresh$.pipe(
      startWith(undefined),
      switchMap(() => this.logService.getLogs())
    ).subscribe({
      next:(newLogs)=>{
        this.logs.set(newLogs); 
      },
      error: (err) => {
        this.errorMessage.set(err?.statusText); 
      }
    });
  }

  getLogs():void{

    this.logService.getLogs().subscribe({
      next:(data) => {
        this.logs.set(data ?? []);
      }, error: (err) => {
        this.logs.set([]);
        this.errorMessage.set(err?.statusText); 
      }
    }); 

  }

  ngOnDestroy():void{

    this.destroy$.next();
    this.destroy$.complete();

  }

}
