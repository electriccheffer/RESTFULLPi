import { ComponentFixture, TestBed } from '@angular/core/testing';
import { SessionStop } from './session-stop';
import { SessionStopService } from '../../services/session-stop';
import { Observable,of, throwError } from 'rxjs';
import { RestartStatus, StopStatus } from '../../generated/models/stop-status';
import { Injectable, Provider } from '@angular/core';
import { Log } from '../../generated/models';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideHttpClient } from '@angular/common/http';
import {RestartService, SessionRestartService} from '../../services/session-restart.service';
import { SessionStartService } from '../../services/session-start.service';
import { Logs } from '../logs/logs';

@Injectable({
  providedIn:"root"
})
class MockSessionRestartService implements RestartService{

  private status:RestartStatus = {success:false}; 
  private errorMessage:string = ''; 

  setRestartStatus(status:RestartStatus){
    this.status = status; 
  }
  
  setError(errorMessage:string){
    this.errorMessage = errorMessage; 
  }

  restartSession(id:string):Observable<RestartStatus>{
    if(this.errorMessage !== '' ){

      return throwError(() => ({statusText:this.errorMessage}));

    }
    return of(this.status); 
  }
}

export function provideMockSessionRestartService():Provider[]{

  return[
   MockSessionRestartService,{
    provide: RestartService,useExisting:MockSessionRestartService
   } 
  ]
}

@Injectable()
class MockSessionStopService extends SessionStopService{
  private status:StopStatus = {success:false}; 
  private errorMessage:string = ''; 
  
  override stopService(id:string):Observable<StopStatus>{
    if(this.errorMessage !== ''){
      return throwError(() => ({
        statusText:this.errorMessage 
      }));

    }
    return of(this.status)
  }

  setError(errorMessage:string){
    this.errorMessage = errorMessage; 
  }

  setStopStatus(status:StopStatus){
    this.status = status; 
  }
}

describe('SessionStop', () => {
  let component: SessionStop;
  let fixture: ComponentFixture<SessionStop>;
  let service: MockSessionStopService;
  let restartService: MockSessionRestartService; 

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [SessionStop],
      providers:[MockSessionStopService,
                {provide:SessionStopService,
                  useExisting:MockSessionStopService},
                  ... provideMockSessionRestartService(),
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(SessionStop);
    component = fixture.componentInstance;
    service = TestBed.inject(MockSessionStopService);
    restartService = TestBed.inject(MockSessionRestartService); 
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('Session stop success',() => {

    fixture.componentRef.setInput('log',{
      id:"123",
      name:"testfile",
      active:true
    }); 
    const stopStatus:StopStatus = {success:true}; 
    service.setStopStatus(stopStatus);

    fixture.detectChanges();
    const compiled = fixture.nativeElement as HTMLElement;
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    button?.click(); 
    fixture.detectChanges();
    const status = compiled.querySelector('.stop-status p'); 
    expect(status)?.toBeTruthy(); 
    expect(status?.textContent)?.toContain('Session Stopped!'); 
  }); 

  it('Session stop failure false',() => {
     fixture.componentRef.setInput('log',{
      id:"123",
      name:"testfile",
      active:true
    });
    const stopStatus:StopStatus = {success:false}; 
    service.setStopStatus(stopStatus); 
    fixture.detectChanges(); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull();
    button?.click();
    fixture.detectChanges();
    const status = compiled.querySelector('.stop-status p');
    expect(status)?.toBeTruthy(); 
    expect(status?.textContent)?.toContain('Session Already Stopped!');
  }); 

  it('Sessions stop error',() => {
    fixture.componentRef.setInput('log',{
      id:"123",
      name:"testfile",
      active:true
    }); 
    let errorMessage = "Internal Server error"; 
    const stopStatus:StopStatus = {success:false}; 
    service.setStopStatus(stopStatus);
    service.setError(errorMessage);  
    fixture.detectChanges(); 

    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull();
    button?.click();
    fixture.detectChanges();
    const status = compiled.querySelector('.stop-status p');
    expect(status).toBeNull(); 
    const errorReply = compiled.querySelector('.error-info p'); 
    expect(errorReply?.textContent)?.toContain(errorMessage);
  }); 

  it('Session active button render stop',() => {

    fixture.componentRef.setInput('log',  {
      id:"123",
      name:"testfile",
      active:true
    });
    fixture.detectChanges();
    const stopStatus:StopStatus = {success:true}; 
    service.setStopStatus(stopStatus); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    expect(button?.textContent).toContain('Stop Logging'); 
    button?.click();
    fixture.detectChanges(); 
    const status = compiled.querySelector('.stop-status p'); 
    expect(status).not.toBeNull(); 
    expect(status?.textContent)?.toContain('Session Stopped!');    
  });

  it('Session inactive button render restart',() => {

    fixture.componentRef.setInput('log',  {
      id:"123",
      name:"testfile",
      active:false
    });
    fixture.detectChanges();
    const stopStatus:StopStatus = {success:true}; 
    service.setStopStatus(stopStatus); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    expect(button?.textContent).toContain('Restart Session'); 
  }); 

  it('Session inactive button press success case',() => {

    fixture.componentRef.setInput('log',  {
      id:"123",
      name:"testfile",
      active:false
    });
    const restartStatus:RestartStatus = {success:true};
    restartService.setRestartStatus(restartStatus); 
    fixture.detectChanges();
    service.setStopStatus(restartStatus); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    expect(button?.textContent).toContain('Restart Session'); 
    button?.click(); 
    fixture.detectChanges();
    const messageHtml = compiled.querySelector('.restart-status p'); 
    expect(messageHtml)?.not.toBeNull(); 
    const message = messageHtml?.textContent; 
    expect(message)?.toContain('Session Restarted'); 
  });


  it('Session inactive button press failure case',() => {

    fixture.componentRef.setInput('log',  {
      id:"123",
      name:"testfile",
      active:false
    });
    const restartStatus:RestartStatus = {success:false};
    restartService.setRestartStatus(restartStatus); 
    fixture.detectChanges();
    service.setStopStatus(restartStatus); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    expect(button?.textContent).toContain('Restart Session'); 
    button?.click(); 
    fixture.detectChanges();
    const messageHtml = compiled.querySelector('.restart-status p'); 
    expect(messageHtml)?.not.toBeNull(); 
    const message = messageHtml?.textContent; 
    expect(message)?.toContain('Session Already Running'); 
  }); 

  it('Session inactive button press failure case with error',() => {

    fixture.componentRef.setInput('log',  {
      id:"123",
      name:"testfile",
      active:false
    });
    const restartStatus:RestartStatus = {success:false};
    restartService.setRestartStatus(restartStatus);
    restartService.setError("Internal Server Error")
    fixture.detectChanges();
    service.setStopStatus(restartStatus); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    expect(button?.textContent).toContain('Restart Session'); 
    button?.click(); 
    fixture.detectChanges();
    const messageHtml = compiled.querySelector('.error-info p'); 
    expect(messageHtml)?.not.toBeNull(); 
    const message = messageHtml?.textContent; 
    expect(message)?.toContain('Internal Server Error'); 
  }); 

});


describe('SessionStopIntegrationTest',() => {

  let service:SessionStopService; 
  let component:SessionStop; 
  let fixture:ComponentFixture<SessionStop>;
  let httpMock:HttpTestingController; 

  beforeEach(async () => {

    TestBed.configureTestingModule({

      providers:[
        SessionStop,
        SessionStopService,
        provideHttpClient(),
        provideHttpClientTesting(),
        ... provideMockSessionRestartService(),
      ]
    });

    fixture = TestBed.createComponent(SessionStop);
    component = fixture.componentInstance; 
    service = TestBed.inject(SessionStopService); 
    httpMock = TestBed.inject(HttpTestingController); 
    await fixture.whenStable();
  }); 

  afterEach(() => {

    httpMock.verify(); 

  }); 

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('SessionStop component and service integration test success',() =>{
    
      let status:StopStatus = {success:true};       
      fixture.componentRef.setInput('log',{name:"file.gpx",
        id: "xyz",
        active:true});
      fixture.detectChanges();  
      const compiled = fixture.nativeElement as HTMLElement; 
      const button = compiled.querySelector('button'); 
      expect(button).not.toBeNull(); 
      button?.click(); 
      const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz/stop"); 
      expect(request.request.method).toBe("POST"); 
      request.flush(status);
      
      fixture.detectChanges(); 
      const htmlStatus = compiled.querySelector('.stop-status p');
      expect(htmlStatus)?.toBeTruthy();
      expect(htmlStatus?.textContent)?.toContain('Session Stopped!'); 
      
      const errorMessage = compiled.querySelector('.error-info p'); 
      expect(errorMessage)?.toBeNull(); 
    });

  it('SessionStop component and service integration test false case', ()=>{

    fixture.componentRef.setInput('log',{name:"file.gpx",
      id: "xyz",
      active:true});
    fixture.detectChanges();  

    let status:StopStatus = {success:false}; 
           
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    button?.click(); 
    const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz/stop"); 
    expect(request.request.method).toBe("POST"); 
    request.flush(status);
    
    fixture.detectChanges(); 
    const htmlStatus = compiled.querySelector('.stop-status p');
    expect(htmlStatus)?.toBeTruthy();
    expect(htmlStatus?.textContent)?.toContain('Session Already Stopped!'); 
    const errorMessage = compiled.querySelector('.error-info p'); 
    expect(errorMessage)?.toBeNull();

  }); 

  it('SessionStop comoponent and service integration test error case',() => {

    fixture.componentRef.setInput('log',{name:"file.gpx",
      id: "xyz",
      active:true});
    fixture.detectChanges();  
    
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    button?.click(); 
    const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz/stop"); 
    expect(request.request.method).toBe("POST"); 
    request.flush('Internal Server Error',{status:500,statusText:"Server Error"});
    
    fixture.detectChanges(); 
    const htmlStatus = compiled.querySelector('.stop-status p');
    expect(htmlStatus)?.toBeNull();
    const errorMessage = compiled.querySelector('.error-info p'); 
    expect(errorMessage?.textContent)?.toContain("Server Error");
  });

});

describe("SessionRestart service integration test", () => {

  let service:SessionStopService; 
  let restartService:SessionRestartService; 
  let component:SessionStop; 
  let fixture:ComponentFixture<SessionStop>;
  let httpMock:HttpTestingController; 
  beforeEach( async () => {

   await TestBed.configureTestingModule({
      imports:[SessionStop], 
      providers:[
        SessionStopService,
        Logs,
        {provide:RestartService, useClass:SessionRestartService}, 
        provideHttpClient(),
        provideHttpClientTesting()
      ]
    }).compileComponents();
    fixture = TestBed.createComponent(SessionStop); 
    component = fixture.componentInstance; 
    httpMock = TestBed.inject(HttpTestingController);
    service = TestBed.inject(SessionStopService);
    restartService = TestBed.inject(SessionRestartService);
    await fixture.whenStable(); 

  }); 

  it("should create", () => {
    expect(component).toBeTruthy(); 
  }); 
  
  it("One active session as stopped restart success", () => {

    fixture.componentRef.setInput('log',{
      id:"xyz",
      name:"tstfile",
      active:false
    }); 
    fixture.detectChanges(); 
    const status:RestartStatus = {success:true}; 
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    expect(button?.textContent)?.toContain("Restart Session");
    button?.click(); 
    const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz/restart"); 
    expect(request.request.method).toBe("POST"); 
    request.flush(status); 

    fixture.detectChanges(); 
    const htmlStatus = compiled.querySelector('.restart-status p'); 
    expect(htmlStatus).not.toBeNull(); 
    expect(htmlStatus?.textContent)?.toContain("Session Restarted"); 
  }); 
  
  it("One active stopped session restart error",() => {

    fixture.componentRef.setInput('log',{name:"file.gpx",
      id: "xyz",
      active:true});
    fixture.detectChanges();  
    
    const compiled = fixture.nativeElement as HTMLElement; 
    const button = compiled.querySelector('button'); 
    expect(button).not.toBeNull(); 
    button?.click(); 
    const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz/stop"); 
    expect(request.request.method).toBe("POST"); 
    request.flush('Internal Server Error',{status:500,statusText:"Server Error"});
 
    fixture.detectChanges(); 
    const htmlStatus = compiled.querySelector('.restart-status p');
    expect(htmlStatus)?.toBeNull();
    const errorMessage = compiled.querySelector('.error-info p'); 
    expect(errorMessage?.textContent)?.toContain("Server Error");

  });
  
}); 