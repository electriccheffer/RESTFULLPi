import { ComponentFixture, TestBed } from '@angular/core/testing';

import { DeleteLog } from './delete-log';
import { Log } from '../../generated/models/log';

describe('DeleteLog', () => {
  let component: DeleteLog;
  let fixture: ComponentFixture<DeleteLog>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [DeleteLog],
    }).compileComponents();

    fixture = TestBed.createComponent(DeleteLog);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it("No logs no delete",() => {

    fixture.detectChanges(); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector("button"); 
    expect(button).toBeNull(); 

  }); 

  it("Log, but active",() => {

    const log:Log = {
      name:"file.gpx",
      id:"xyz",
      active: true
    }; 
    fixture.componentRef.setInput('log',log); 
    fixture.detectChanges(); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector("button"); 
    expect(button).toBeNull(); 

  });

  it("Log, but not active",() => {

      const log:Log = {
        name:"file.gpx",
        id:"xyz",
        active:false
      }; 
      fixture.componentRef.setInput('log',log); 
      fixture.detectChanges();
      const compiled = fixture.nativeElement as HTMLElement; 
      const button = compiled.querySelector("button"); 
      expect(button).not.toBeNull();
      expect(button?.textContent).toContain("Delete Session"); 
      
  }); 

});
