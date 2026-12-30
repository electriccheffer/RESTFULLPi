import { ComponentFixture, TestBed } from '@angular/core/testing';

import { DeleteLog } from './delete-log';
import { Log } from '../../generated/models/log';
import {DeleteStatus} from '../../generated/models/delete-status'
import {DeleteLogService,DeleteService} from '../../services/delete-log.service'
import { Observable,of, throwError } from 'rxjs';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideHttpClient } from '@angular/common/http';


export class MockDeleteLogService extends DeleteLogService{

    status:DeleteStatus = {success:true}; 
    errorMessage:string = ""; 

    setStatus(status:DeleteStatus):void{
      this.status = status; 
    }

    setError(errorMessage:string):void{
      this.errorMessage = errorMessage; 
    }

    override deleteLog(id: string): Observable<DeleteStatus> {
      if(this.errorMessage === ""){
        return of(this.status); 
      }
      else{
           return throwError(() => ({statusText:this.errorMessage}));   
      }
    }
}


describe('DeleteLog', () => {
  let component: DeleteLog;
  let fixture: ComponentFixture<DeleteLog>;
  let service: MockDeleteLogService; 
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [DeleteLog],
      providers:[{provide:DeleteLogService,useClass:MockDeleteLogService}]
    }).compileComponents();

    fixture = TestBed.createComponent(DeleteLog);
    component = fixture.componentInstance;
    service = TestBed.inject(DeleteLogService) as MockDeleteLogService; 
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

  
  it("Log, with mock service error case ",() => {

    const log:Log = {
      name:"file.gpx",
      id:"xyz",
      active:false
    }
    service.setError("some error"); 
    fixture.componentRef.setInput('log',log); 
    fixture.detectChanges(); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector("button") as HTMLButtonElement; 
    expect(button).not.toBeNull();
    expect(button?.textContent).toContain("Delete Session"); 
    button?.click(); 
    fixture.detectChanges();
   
    const message = compiled.querySelector("p"); 
    expect(message?.textContent).toContain("some error");

     const refreshedButton = compiled.querySelector("button");
    expect(refreshedButton).toBeNull();
  }); 

});

describe("Delete Log Service Integration Test",() => {

  let component:DeleteLog; 
  let service:DeleteService; 
  let fixture:ComponentFixture<DeleteLog>; 
  let httpMock:HttpTestingController; 

  beforeEach(async () => {

    await TestBed.configureTestingModule({
      imports:[DeleteLog],
      providers:[{provide:DeleteLogService,useClass:DeleteService},
                provideHttpClient,
                provideHttpClientTesting(),
      ]
    }).compileComponents();

    httpMock = TestBed.inject(HttpTestingController); 
    fixture = TestBed.createComponent(DeleteLog); 
    component = fixture.componentInstance; 
    service = TestBed.inject(DeleteService);
    await fixture.whenStable(); 
  });
  
  afterEach(() => {

    httpMock.verify();
  }); 

  it("should create integration test Component and Service",() => {

    expect(component).toBeTruthy(); 
  }); 

  it("Integration test initial case non-empty success response ", () => {

    let log:Log = {
      name:"file.gpx",
      id:"xyz",
      active:false
    }; 
    fixture.componentRef.setInput("log",log);  
    fixture.detectChanges(); 
    
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector("button") as HTMLButtonElement; 
    expect(button).not.toBeNull(); 
    expect(button?.textContent).toContain("Delete Session");
    button?.click();
    fixture.detectChanges();
    
    let response:DeleteStatus = {success:true}; 
    const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz"); 
    expect(request.request.method).toBe("DELETE");
    request.flush(response); 
    fixture.detectChanges();         
  }); 

  it("Integration test error case",() => {

    let log:Log = {
      name:"file.gpx",
      id:"xyz",
      active:false
    }; 
    
    fixture.componentRef.setInput("log",log); 
    fixture.detectChanges(); 
    
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector("button") as HTMLButtonElement; 
    expect(button).not.toBeNull();
    expect(button?.textContent).toContain("Delete Session"); 
    button?.click(); 
    fixture.detectChanges();
    
    let request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz"); 
    expect(request.request.method).toBe("DELETE"); 
    request.flush({message:"Internal Server Error"},{status:500,statusText:"Internal Server Error"});
    
    fixture.detectChanges();
    let errorText = compiled.querySelector("p") as HTMLElement; 
    expect(errorText).not.toBeNull();
    expect(errorText?.textContent).toContain("Internal Server Error"); 

  }); 

}); 
