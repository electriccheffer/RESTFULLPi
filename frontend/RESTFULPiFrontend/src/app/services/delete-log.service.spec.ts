import { HttpTestingController, provideHttpClientTesting } from "@angular/common/http/testing";
import { DeleteService } from "./delete-log.service";
import { TestBed } from "@angular/core/testing";
import { HttpErrorResponse, provideHttpClient } from "@angular/common/http";
import { DeleteStatus } from "../generated/models/delete-status";

describe("Delete Log service unit test", () => {

    let service:DeleteService; 
    let httpMock:HttpTestingController; 
    

    beforeEach(() => {

        TestBed.configureTestingModule({

            providers:[
                DeleteService,
                provideHttpClient(),
                provideHttpClientTesting() 
            ]

        }); 
        service = TestBed.inject(DeleteService); 
        httpMock = TestBed.inject(HttpTestingController); 
    }); 

    afterEach(() => {
        httpMock.verify(); 
    }); 

    it("Should Create",() => {

        expect(service).toBeTruthy(); 

    }); 

    it("Success response",() => {

        let expected:DeleteStatus = {success:true}; 
        let id:string = "xyz"; 
        service.deleteLog(id).subscribe((response) => {
            expect(response).toEqual(expected);
        }); 
        const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz"); 
        expect(request.request.method).toBe("DELETE"); 
        request.flush(expected); 

    });

    it("Failed response",() => {

        let expected:DeleteStatus = {success:false}; 
        let id:string = "xyz"; 
        service.deleteLog(id).subscribe((response) => {
            expect(response).toEqual(expected); 
        }); 
        const request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz")
        expect(request.request.method).toBe("DELETE"); 
        request.flush(expected); 
    }); 

    it("Error response",() => {

        let caughtError:HttpErrorResponse; 
        let id:string = "xyz"; 
        service.deleteLog(id).subscribe({
            next: () => {
                throw new Error("expected error none given"); 
            },
            error: (err) => {
                expect(err.statusText).toContain("Internal Server Error"); 
            },

        });
        
        let request = httpMock.expectOne("http://192.168.4.1:8080/logs/sessions/xyz"); 
        expect(request.request.method).toBe("DELETE"); 
        request.flush({message:"Server Failure"},{status:500,statusText:"Internal Server Error"}); 
    }); 
    
}); 