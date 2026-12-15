import { HttpTestingController, provideHttpClientTesting } from "@angular/common/http/testing";
import { DeleteService } from "./delete-log.service";
import { TestBed } from "@angular/core/testing";
import { provideHttpClient } from "@angular/common/http";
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
        request.flush(expected); 

    });
    
}); 