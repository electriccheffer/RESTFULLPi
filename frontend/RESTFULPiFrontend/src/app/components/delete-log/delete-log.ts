import { Component, Input, signal } from '@angular/core';
import { Log } from '../../generated/models';
import { DeleteLogService } from '../../services/delete-log.service';
import { DeleteStatus } from '../../generated/models/delete-status';
import { RefreshLogsService } from '../../services/refresh.service';

@Component({
  selector: 'app-delete-log',
  imports: [],
  templateUrl: './delete-log.html',
  styleUrl: './delete-log.css',
})
export class DeleteLog {
@Input() log!:Log;
private service:DeleteLogService;
private status?:DeleteStatus; 
readonly errorMessage = signal<string | null>(null); 

constructor(service:DeleteLogService,private refreshLogService:RefreshLogsService){this.service = service}

deleteLog():void{
  if(this.log.id == null ){
    this.errorMessage.set("missing id"); 
    return 
  }
  this.service.deleteLog(this.log.id).subscribe({
    next: (data) => {
      this.status = data;
      this.refreshLogService.triggerRefresh(); 
    },
    error: (err) => {
      this.errorMessage.set(err?.statusText); 
    }

  })
} 

}
