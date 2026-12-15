import { HttpTestingController, provideHttpClientTesting } from "@angular/common/http/testing";
import { DeleteService } from "./delete-log.service";
import { TestBed } from "@angular/core/testing";
import { provideHttpClient } from "@angular/common/http";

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


    
}); 