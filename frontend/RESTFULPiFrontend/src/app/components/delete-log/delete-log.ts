import { Component, Input } from '@angular/core';
import { Log } from '../../generated/models';

@Component({
  selector: 'app-delete-log',
  imports: [],
  templateUrl: './delete-log.html',
  styleUrl: './delete-log.css',
})
export class DeleteLog {

@Input() log!:Log;



}
