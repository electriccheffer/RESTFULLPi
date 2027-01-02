import { ComponentFixture, TestBed, tick } from '@angular/core/testing';
import {LogService} from '../../services/log.service';
import { Logs } from './logs';
import { Observable,of, throwError } from 'rxjs';
import {Log} from '../../generated/models/log';
import { ChangeDetectorRef, Injectable } from '@angular/core';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideHttpClient } from '@angular/common/http';
import { MockSessionStartService } from '../session-start/session-start.spec';
import { SessionStartService } from '../../services/session-start.service';
import { SessionStart } from '../session-start/session-start';
import { StartStatus } from '../../generated/models';
import { SessionStop } from '../session-stop/session-stop';
import { By } from '@angular/platform-browser';
import { provideMockSessionRestartService } from '../session-stop/session-stop.spec';
import { RefreshLogsService } from '../../services/refresh.service';
import { RestartStatus, StopStatus } from '../../generated/models/stop-status';
import { RestartService, SessionRestartService } from '../../services/session-restart.service';
import { DeleteStatus } from '../../generated/models/delete-status';
import { DeleteLogService, DeleteService } from '../../services/delete-log.service';
@Injectable({

  providedIn:'root',

})
export class MockLogService extends LogService{

  private logs:Log[] = [];
  private errorMessage:string = ""; 

  setLogs(newLogs:Log[]):void{

    this.logs = newLogs;
  }

  override getLogs():Observable<Log[]>{
    if(this.errorMessage !== ""){
      return throwError(() => ({
        statusText:this.errorMessage
      }));
    }
    return of(this.logs); 
  }

  setError(errorMessage:string){
    this.errorMessage = errorMessage; 
  }

}

describe('Logs', () => {
  let component: Logs;
  let fixture: ComponentFixture<Logs>;
  let mockLogService: MockLogService ; 

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [Logs],
      providers:[{

        provide:LogService,
        useClass:MockLogService

      },DeleteLogService, ... provideMockSessionRestartService(), ]
    }).compileComponents();
    mockLogService = TestBed.inject(LogService)as unknown as MockLogService;
    fixture = TestBed.createComponent(Logs);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
  
  it('empty list behavior', () => {
    
    const compiled = fixture.nativeElement as HTMLElement; 
    const emptyState = compiled.querySelector('.empty-log-list');
    expect(emptyState).toBeTruthy();
    expect(emptyState?.textContent).toBe('There are no current logs');

  }); 

  it('list with one value', () => {
    
    const log: Log = { name: 'firstLog' };
    mockLogService.setLogs([log]);
    fixture = TestBed.createComponent(Logs); 
    component = fixture.componentInstance;
    fixture.detectChanges(); 
    component.ngOnInit(); 
    const compiled = fixture.nativeElement as HTMLElement;
    const cell = compiled.querySelector(`[data-testid="logName-${log.name}"]`);

    expect(cell).not.toBeNull();
    expect(cell?.textContent?.trim()).toBe('firstLog');

  }); 

  it('list with multiple values',() => {

    const log: Log = { name: 'firstLog' };
    const logTwo: Log = {name:'secondLog'}
    mockLogService.setLogs([log,logTwo]);
    fixture = TestBed.createComponent(Logs); 
    component = fixture.componentInstance;
    fixture.detectChanges(); 
    component.ngOnInit(); 
    const compiled = fixture.nativeElement as HTMLElement;
    const cell = compiled.querySelector(`[data-testid="logName-${logTwo.name}"]`);

    expect(cell).not.toBeNull();
    expect(cell?.textContent?.trim()).toBe('secondLog');
    const cellTwo = compiled.querySelector(`[data-testid="logName-${log.name}"]`);
    expect(cellTwo).not.toBeNull();
    expect(cellTwo?.textContent?.trim()).toBe('firstLog');
  })

  it('error case',() => {
    
    const errorMessage = "Internal Server Error"; 
    mockLogService.setError(errorMessage);
    fixture = TestBed.createComponent(Logs); 
    component = fixture.componentInstance; 
    fixture.detectChanges();
    component.ngOnInit(); 
    fixture.detectChanges(); 
    const compiled = fixture.nativeElement as HTMLElement; 
    const message = compiled.querySelector('.error-info p');
    expect(message).not.toBeNull(); 
    expect(message?.textContent).toContain(errorMessage); 
  }); 
});

describe("Logs Component LogService Integration test",() => {

  let component:Logs;
  let logService:LogService; 
  let fixture:ComponentFixture<Logs>; 
  let httpTesting: HttpTestingController; 

  beforeEach(async() => {

    await TestBed.configureTestingModule({
      imports:[Logs],
      providers:[
        LogService,
        DeleteLogService,
        provideHttpClient(),
        provideHttpClientTesting(),
        ... provideMockSessionRestartService(), 
      ],

    }).compileComponents();

    httpTesting = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Logs);
    component = fixture.componentInstance;
  }); 

  afterEach(() => {

    httpTesting.verify();

  });

  it('Integration Test for displaying empty logs',()=>{

    const apiResponse:Log[] = []; 

    fixture.detectChanges();
    
    const request = httpTesting.expectOne('http://192.168.4.1:8080/logs');
    expect(request.request.method).toBe("GET");
    request.flush(apiResponse);

    fixture.detectChanges();
    const compiled = fixture.nativeElement as HTMLElement; 
    const rows = compiled.querySelector('.empty-log-list');
    expect(rows).not.toBeNull();
    expect(rows?.textContent).toBe('There are no current logs'); 
  });
  
  it('Integration Test for displaying one log',async()=>{
    const log:Log = {
      name:'logOne',
    }
    const apiResponse:Log[] = [log]; 

    fixture.detectChanges();

    const request = httpTesting.expectOne('http://192.168.4.1:8080/logs');
    expect(request.request.method).toBe("GET");
    request.flush(apiResponse);
    
    fixture.debugElement.injector.get(ChangeDetectorRef).detectChanges();
    fixture.detectChanges();
    
    const compiled = fixture.nativeElement as HTMLElement; 
    const rows = compiled.querySelector(`[data-testid="logName-${log.name}"]`);
    expect(rows).not.toBeNull();
    expect(rows?.textContent?.trim()).toBe(log.name);
  });

  it('Integration Test for displaying two logs',()=>{

    const log:Log = {
      name:'logOne',
    }

    const logTwo:Log = {

      name:'logTwo',

    }
    const apiResponse:Log[] = [log,logTwo]; 

    fixture.detectChanges();

    const request = httpTesting.expectOne('http://192.168.4.1:8080/logs');
    expect(request.request.method).toBe("GET");
    request.flush(apiResponse);
    
    fixture.debugElement.injector.get(ChangeDetectorRef).detectChanges();
    fixture.detectChanges();
    
    const compiled = fixture.nativeElement as HTMLElement; 
    const rows = compiled.querySelector(`[data-testid="logName-${log.name}"]`);
    expect(rows).not.toBeNull();
    expect(rows?.textContent?.trim()).toBe(log.name);

    const rowsTwo = compiled.querySelector(`[data-testid="logName-${logTwo.name}"]`);
    expect(rowsTwo).not.toBeNull();
    expect(rowsTwo?.textContent?.trim()).toBe(logTwo.name);
  });

  it('Integration Test for error case',() => {

    fixture.detectChanges(); 
    const request = httpTesting.expectOne('http://192.168.4.1:8080/logs'); 
    expect(request.request.method).toBe("GET"); 
    request.flush({message:"Internal Server Error"},{status:500,statusText:'Internal Server Error'});

    fixture.detectChanges(); 

    const compiled = fixture.nativeElement as HTMLElement; 
    const errorMessage = compiled.querySelector('.error-info p'); 
    expect(errorMessage).not.toBeNull(); 
    expect(errorMessage?.textContent).toContain("Internal Server Error"); 
  }); 

}); 

describe("Integration Test with Logs and SessionStartComponent",()=>{

  let logsComponent:Logs;  
  let logsFixture:ComponentFixture<Logs>; 
  let sessionStartComponent:SessionStart;
  let sessionStartFixture:ComponentFixture<SessionStart>;  
  let httpTesting: HttpTestingController; 

  beforeEach(async() => {

    await TestBed.configureTestingModule({
      imports:[Logs],
      providers:[
        provideHttpClient(),
        provideHttpClientTesting(),
        SessionStart,
        Logs,
        DeleteLogService,
        ... provideMockSessionRestartService(), 
      ]
    }).compileComponents();

    sessionStartFixture = TestBed.createComponent(SessionStart)
    sessionStartComponent = sessionStartFixture.componentInstance; 
    httpTesting = TestBed.inject(HttpTestingController);
    logsFixture = TestBed.createComponent(Logs);
    logsComponent = logsFixture.componentInstance; 
  });

  afterEach(() => {

      httpTesting.verify();

  }); 

    it("Should Initialize and Create",() => {
      expect(logsComponent).toBeTruthy(); 
      expect(sessionStartComponent).toBeTruthy(); 
    });

    it("Success case log created",() => {

      const expectedLog:Log = {name:'09_01_2026.gpx'}; 
      const expectedLogs:Log[] = [expectedLog]; 
      const expectedSessionResponse:StartStatus = {name:'09_01_2026.gpx'}; 
      logsFixture.detectChanges();
      
      const initialGet = httpTesting.expectOne('http://192.168.4.1:8080/logs'); 
      expect(initialGet.request.method).toBe("GET"); 
      initialGet.flush([]);

      const sessionStartCompiled = sessionStartFixture.nativeElement as HTMLElement; 
      const sessionStartButton = sessionStartCompiled.querySelector('button'); 
      expect(sessionStartButton).not.toBeNull(); 
      sessionStartButton?.click(); 

      const request = httpTesting.expectOne('http://192.168.4.1:8080/logs/sessions');
      expect(request.request.method).toBe("POST");
      request.flush(expectedSessionResponse); 
      
      const getRequest = httpTesting.expectOne('http://192.168.4.1:8080/logs');
      expect(getRequest.request.method).toBe("GET");
      getRequest.flush(expectedLogs); 

      logsFixture.detectChanges();
      
      const compiled = logsFixture.nativeElement as HTMLElement; 
      const rows = compiled.querySelector(`[data-testid="logName-${expectedLog.name}"]`);
      expect(rows).not.toBeNull();
      expect(rows?.textContent?.trim()).toContain(expectedLog.name); 
    }); 

    it("Failure case no log created ", () =>{

      logsFixture.detectChanges(); 
      const initialGet = httpTesting.expectOne('http://192.168.4.1:8080/logs');
      expect(initialGet.request.method).toBe("GET");
      initialGet.flush([]);


      const sessionStartCompiled = sessionStartFixture.nativeElement as HTMLElement; 
      const sessionStartButton = sessionStartCompiled.querySelector('button'); 
      expect(sessionStartButton).not.toBeNull(); 
      sessionStartButton?.click(); 

      const postRequest = httpTesting.expectOne('http://192.168.4.1:8080/logs/sessions');
      expect(postRequest.request.method).toBe("POST");
      postRequest.flush({message:"Internal Server Error"},{status:500,statusText:'Internal Server Error'});

      const refreshRequest = httpTesting.expectOne('http://192.168.4.1:8080/logs');
      expect(refreshRequest.request.method).toBe("GET"); 
      refreshRequest.flush([]); 
      logsFixture.detectChanges(); 

      const pageData = logsFixture.nativeElement.querySelector('.empty-log-list'); 
      expect(pageData).toBeTruthy(); 
      expect(pageData.textContent).toContain('There are no current logs');
    }); 

  });
  
  describe('Integration test Logs component and SessionStop',() => {

    let component:Logs; 
    let httpMock:HttpTestingController; 
    let fixture:ComponentFixture<Logs>; 
    
    beforeEach(async () => {
      await TestBed.configureTestingModule({
        imports:[
          Logs,
          SessionStop,
          SessionStart
        ],
        providers:[
          LogService,
          SessionStartService,
          provideHttpClient(),
          provideHttpClientTesting(),
          ... provideMockSessionRestartService(),
          DeleteLogService
        ]
      });
      fixture = TestBed.createComponent(Logs);
      component = fixture.componentInstance; 
      httpMock = TestBed.inject(HttpTestingController);
      await fixture.whenStable(); 
    });

    afterEach(() => {
      httpMock.verify();
    });

    it('should create',() => {
      let emptyLogs:Logs[] = []; 
      const request = httpMock.expectOne('http://192.168.4.1:8080/logs');
      expect(request.request.method).toBe("GET"); 
      request.flush(emptyLogs); 
      fixture.detectChanges();
      expect(component).toBeTruthy(); 
    }); 

    it('Integration test logs component and session stop component empty list',() => {

      let emptyLogs:Log[] = []; 
      const request = httpMock.expectOne('http://192.168.4.1:8080/logs');
      expect(request.request.method).toBe("GET"); 
      request.flush(emptyLogs); 
      fixture.detectChanges(); 

      const compiled = fixture.nativeElement as HTMLElement; 
      const empty = compiled.querySelector('.empty-log-list');
      expect(empty).not.toBeNull();
      expect(empty?.textContent)?.toContain('There are no current logs'); 
      
      const emptyComponent = compiled.querySelector('app-session-stop');
      expect(emptyComponent).toBeNull(); 
    }); 

    it('Integration test logs component and session stop component non empty list',() => {

      let exampleLog: Log = {
        name:'file.gpx',
        id:'xyz',
        active:true};   
      const logList:Log[] = [exampleLog]; 
      const request = httpMock.expectOne('http://192.168.4.1:8080/logs');
      expect(request.request.method).toBe("GET"); 
      request.flush(logList); 
      fixture.detectChanges();

      const compiled = fixture.nativeElement as HTMLElement; 
      const nonEmpty = compiled.querySelector(`[data-testid="logName-${exampleLog.name}"]`);
      expect(nonEmpty).not.toBeNull();
      expect(nonEmpty?.textContent)?.toContain(exampleLog.name); 
      
      const nonEmptyCompoenent = compiled.querySelector('app-session-stop'); 
      expect(nonEmptyCompoenent).not.toBeNull();

      const logSession = fixture.debugElement.query(By.directive(SessionStop));
      expect(logSession).not.toBeNull();
      const logInstance = logSession.componentInstance as SessionStop;
      expect(logInstance.log).toEqual(exampleLog); 
    }); 

    it('Integration Test logs component and session stop component press stop',() => {
      
      let log:Log = {
        name:'file.gpx',
        id:'xyz',
        active:true
      }; 
      const logList:Log[] = [log]; 
      const request = httpMock.expectOne('http://192.168.4.1:8080/logs');
      expect(request.request.method).toBe("GET");
      request.flush(logList); 
      fixture.detectChanges(); 

      const compiled = fixture.nativeElement as HTMLElement; 
      const nonEmptyLogs = compiled.querySelector(`[data-testid="logName-${log.name}"]`);
      expect(nonEmptyLogs).not.toBeNull();
      expect(nonEmptyLogs?.textContent).toContain(log.name);  
      const currentButton = compiled.querySelector("app-session-stop button") as HTMLButtonElement; 
      expect(currentButton).not.toBeNull(); 
      currentButton?.click();

      let stopStatus:StopStatus = {success:true}; 
      const stopRequest = httpMock.expectOne('http://192.168.4.1:8080/logs/sessions/xyz/stop'); 
      expect(stopRequest.request.method).toBe("POST"); 
      stopRequest.flush(stopStatus); 

      log.active = false;
      const newLogs:Log[] = [log]; 
      const refreshRequest = httpMock.expectOne('http://192.168.4.1:8080/logs'); 
      expect(refreshRequest.request.method).toBe("GET");
      refreshRequest.flush(newLogs);   
      fixture.detectChanges(); 

      const restartButton = compiled.querySelector("app-session-stop button") as HTMLButtonElement; 
      expect(restartButton).not.toBeNull(); 
      expect(restartButton?.textContent).toContain("Restart Session"); 

    }); 

    

  }); 

  describe("Logs component RefreshLogsService Integration Test", () => {
      
      let service:RefreshLogsService; 
      let component:Logs; 
      let fixture:ComponentFixture<Logs>; 
      let httpMock:HttpTestingController; 

      beforeEach(() => {
        TestBed.configureTestingModule({
          providers:[
            provideHttpClient(),
            provideHttpClientTesting(),
            RefreshLogsService,
            LogService,
            DeleteLogService,
            ... provideMockSessionRestartService()
          ]
        }).compileComponents(); 

        fixture = TestBed.createComponent(Logs); 
        component = fixture.componentInstance; 
        httpMock = TestBed.inject(HttpTestingController); 
        service = TestBed.inject(RefreshLogsService); 
      });

      afterEach(() => {
        httpMock.verify(); 
      }); 

      it("does create",() => {
        expect(component).toBeTruthy(); 
      }); 

      it("responds to signal from service success flush new logs", () => {

        const logs:Log[] = []; 
        fixture.detectChanges();
        const logsRequest = httpMock.expectOne('http://192.168.4.1:8080/logs');
        expect(logsRequest.request.method).toBe("GET"); 
        logsRequest.flush(logs); 

        const log:Log = {name:"gpsfile.gpx",id:"xyz",active:true}; 
        const newLogs:Log[] = [log]; 
        service.triggerRefresh(); 
        const refreshRequest = httpMock.expectOne('http://192.168.4.1:8080/logs'); 
        expect(refreshRequest.request.method).toBe("GET"); 
        refreshRequest.flush(newLogs); 

        fixture.detectChanges(); 
        const compiled = fixture.nativeElement as HTMLElement; 
        const renderedLogs = compiled.querySelector(`[data-testid="logName-${log.name}"]`);
        expect(renderedLogs).not.toBeNull();
        expect(renderedLogs?.textContent)?.toContain('gpsfile.gpx'); 
      }); 

     

  }); 


  describe("Integration Test Restart session and logs component",() => {
  
    let component:Logs; 
    let fixture:ComponentFixture<Logs>; 
    let httpMock:HttpTestingController; 

    beforeEach(() => {
      TestBed.configureTestingModule({
        providers:[
          provideHttpClient(),
          provideHttpClientTesting(),
          DeleteLogService,
          {provide:RestartService,useClass:SessionRestartService}
        ]
      }).compileComponents(); 

      fixture = TestBed.createComponent(Logs); 
      component = fixture.componentInstance; 
      httpMock = TestBed.inject(HttpTestingController); 
    }); 


    afterEach(() => {
      httpMock.verify(); 
    }); 

    it("Integration test Log restart session stopped",() => {
      
      fixture.detectChanges(); 

      let log:Log = {
        name:'flie.gps',
        id:'xyz',
        active:false
      }; 
      
      const logs:Log[] = [log]; 
      const request = httpMock.expectOne('http://192.168.4.1:8080/logs'); 
      expect(request.request.method).toBe("GET"); 
      request.flush(logs);

      fixture.detectChanges(); 
      
      const compiled = fixture.nativeElement as HTMLElement;
      const button = compiled.querySelector("app-session-stop button") as HTMLButtonElement; 
      expect(button).not.toBeNull();
      expect(button?.textContent).toContain("Restart Session"); 
      expect(button?.disabled).toBe(false); 
      button?.click();  

      fixture.detectChanges(); 
      
      const restartStatus:RestartStatus = {success:true}; 
      const buttonRequest = httpMock.expectOne('http://192.168.4.1:8080/logs/sessions/xyz/restart'); 
      expect(buttonRequest.request.method).toBe("POST");
      buttonRequest.flush(restartStatus);
      
      let refreshLog:Log = {
        name:'file.gps',
        id:'xyz',
        active:true
      };

      let refreshList:Log[] = [refreshLog]; 
      const refreashRequest = httpMock.expectOne("http://192.168.4.1:8080/logs");
      expect(refreashRequest.request.method).toBe("GET");
      refreashRequest.flush(refreshList);
      
      fixture.detectChanges(); 
      
      const newLogCompiled = fixture.nativeElement as HTMLElement; 
      const newButton = newLogCompiled.querySelector("app-session-stop button") as HTMLButtonElement; 
      expect(newButton).not.toBeNull(); 
      expect(newButton?.textContent).toContain("Stop Logging"); 
    });


    it("Integration test Log restart session stopped error case",() => {

      fixture.detectChanges(); 
      
      let log:Log = {
        name:'flie.gps',
        id:'xyz',
        active:false
      }; 
      
      const logs:Log[] = [log]; 
      const request = httpMock.expectOne('http://192.168.4.1:8080/logs'); 
      expect(request.request.method).toBe("GET"); 
      request.flush(logs);

      fixture.detectChanges(); 
      
      const compiled = fixture.nativeElement as HTMLElement;
      const button = compiled.querySelector("app-session-stop button") as HTMLButtonElement; 
      expect(button).not.toBeNull();
      expect(button?.textContent).toContain("Restart Session"); 
      expect(button?.disabled).toBe(false); 
      button?.click();  

      fixture.detectChanges(); 
      
      const buttonRequest = httpMock.expectOne('http://192.168.4.1:8080/logs/sessions/xyz/restart'); 
      expect(buttonRequest.request.method).toBe("POST");
      buttonRequest.flush({message:"Internal Server Error"},{status:500,statusText:"Internal Server Error"});
      fixture.detectChanges(); 

      let refreshLog:Log = {
        name:'file.gps',
        id:'xyz',
        active:false
      };
      
      let refreshList:Log[] = [refreshLog]; 
      const refreashRequest = httpMock.expectOne("http://192.168.4.1:8080/logs");
      expect(refreashRequest.request.method).toBe("GET");
      refreashRequest.flush(refreshList);
  
      
      const newLogCompiled = fixture.nativeElement as HTMLElement; 
      const newButton = newLogCompiled.querySelector("app-session-stop button") as HTMLButtonElement; 
      expect(newButton).not.toBeNull(); 
      expect(newButton?.textContent).toContain("Restart Session");
  
      const errorElement = fixture.nativeElement as HTMLElement; 
      const errorMessage = errorElement.querySelector("app-session-stop .error-info p"); 
      expect(errorMessage).not.toBeNull(); 
      expect(errorMessage?.textContent).toContain("Error Starting Log");
    });

  });
  

  describe("Integration test DeleteLog and Log components",() => {

    let component:Logs; 
    let fixture:ComponentFixture<Logs>; 
    let httpMock:HttpTestingController; 
    beforeEach(() => {
      TestBed.configureTestingModule({
        providers:[provideHttpClient(),
          provideHttpClientTesting(),
          RestartService,
          {provide:DeleteLogService,useClass:DeleteService}
        ]
      }).compileComponents();
      fixture = TestBed.createComponent(Logs); 
      component = fixture.componentInstance; 
      httpMock = TestBed.inject(HttpTestingController);
    }); 

    afterEach(() => {
      httpMock.verify();
    });

    it("Integration Test Non-Empty list successful delete",() => {

        let logOne:Log = {
            name:"file.gpx",
            id:"xyz",
            active:false
        }; 
        
        let logTwo:Log = {
            name:"fileTwo.gpx",
            id:"lmno",
            active:true
        };
        
        let logs:Log[] = [logOne,logTwo];
        
        fixture.detectChanges();
        
        const request = httpMock.expectOne("http://192.168.4.1:8080/logs"); 
        expect(request.request.method).toBe("GET"); 
        request.flush(logs); 
        
        fixture.detectChanges(); 
        
        const compiled = fixture.nativeElement as HTMLElement; 
        const button = compiled.querySelector(`[data-testid="delete-status-${logOne.name}"] button`) as HTMLButtonElement; 
        expect(button).not.toBeNull(); 
      
        const nonButton = compiled.querySelector(`[data-testid="delete-status-${logTwo.name}"] button`) as HTMLButtonElement
        expect(nonButton).toBeNull();
        
        button.click(); 
        
        fixture.detectChanges(); 
        const deleteResponse:DeleteStatus = {success:true}; 
        const deleteRequest = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz"); 
        expect(deleteRequest.request.method).toBe("DELETE"); 
        deleteRequest.flush(deleteResponse);

        let refreshedLogs:Log[] = [logTwo]; 
        const refreshRequest = httpMock.expectOne("http://192.168.4.1:8080/logs"); 
        expect(refreshRequest.request.method).toBe("GET"); 
        refreshRequest.flush(refreshedLogs); 
    }); 


  }); 