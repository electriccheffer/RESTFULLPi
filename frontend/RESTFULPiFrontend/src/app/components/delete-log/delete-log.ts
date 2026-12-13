import { Component, Input, signal } from '@angular/core';
import { Log } from '../../generated/models';
import { DeleteLogService } from '../../services/delete-log.service';

@Component({
  selector: 'app-delete-log',
  imports: [],
  templateUrl: './delete-log.html',
  styleUrl: './delete-log.css',
})
export class DeleteLog {
@Input() log!:Log;
private service:DeleteLogService; 
readonly errorMessage = signal<string | null>(null); 

constructor(service:DeleteLogService){this.service = service}

deleteLog():void{
  if(this.log.id == null ){
    this.errorMessage.set("missing id"); 
    return 
  }
  this.service.deleteLog(this.log.id).subscribe({

    error: (err) => {
      this.errorMessage.set(err?.statusText); 
    }

  })
} 

}
