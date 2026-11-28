import { TestBed } from "@angular/core/testing";
import{RefreshLogsService} from "./refresh.service"; 
import { Subscription} from "rxjs";

export class MockSubscriber{

    private notified:boolean = false; 
    private readonly subscription:Subscription; 

    constructor(private refreshService:RefreshLogsService){
        this.subscription = refreshService.refresh$.subscribe(() => {
            this.setNotified(); 
        });   
    }

    setNotified():void{this.notified = true;}
    
    getNotified():boolean{return this.notified;}
    
    destroy():void{
            this.subscription.unsubscribe(); 
    }
    
}

describe('Refresh Service Unit Test', () => {

    let service:RefreshLogsService; 
    let subscriber:MockSubscriber; 
    beforeEach(() => {
        TestBed.configureTestingModule({
            providers:[RefreshLogsService]
        });
        service = TestBed.inject(RefreshLogsService); 
        subscriber = new MockSubscriber(service); 

    }); 
    
    afterEach(() => {
        subscriber.destroy()
    });

    it("Does notify", () => {
        service.triggerRefresh(); 
        const notified = subscriber.getNotified();
        expect(notified).toBe(true); 

    }); 

});     