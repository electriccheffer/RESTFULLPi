package handler

import "net/http"
import "encoding/json"
import "io/fs"
import "time"
import "crypto/rand"
import "encoding/hex"
import "errors"
import "restfulpi/internal/models"


type FrontendHandler struct{

	fileServer http.Handler
	fileSystem fs.FS		

} 

func NewFrontendHandler(fileSystem fs.FS) *FrontendHandler {
	
	fileServer := http.FileServer(http.FS(fileSystem))
	frontHandler := &FrontendHandler{fileServer,fileSystem}
	return frontHandler 
	
}

func (fh *FrontendHandler) ServeHTTP(response http.ResponseWriter,request *http.Request) {
	
	path := request.URL.Path
	if path != "/"{
		
		if file,err := fh.fileSystem.Open(path[1:]) ; err != nil{
	
			request.URL.Path = "/"
		} else{
				
			stat, err := file.Stat()
			if err != nil || stat.IsDir() {
				request.URL.Path = "/"
			}
			_ = file.Close()  
		}
	}	
	
	fh.fileServer.ServeHTTP(response,request)
}

type StatusHandler struct{}

func NewStatusHandler() *StatusHandler{
	
	sh := &StatusHandler{}
	return sh
	
}

func (sh *StatusHandler) ServeHTTP(response http.ResponseWriter,request *http.Request){
	
	status := models.Status{Device:"RESTFULPi",Status:"Online"}
	encodedStatus,err := json.Marshal(status)
	if err != nil{
		response.WriteHeader(http.StatusInternalServerError)
		http.Error(response,err.Error(),http.StatusInternalServerError)
		return
	}		
	response.WriteHeader(http.StatusOK)
	response.Write(encodedStatus)
		
	return

}

type GetLogsHandler struct{
	sessionManager SessionManagerService
}

func NewGetLogsHandler(sessionManager SessionManagerService) *GetLogsHandler{
	lh := &GetLogsHandler{sessionManager:sessionManager}
	return lh 
}

func (glh *GetLogsHandler) ServeHTTP(response http.ResponseWriter,request *http.Request){
		
	sessions := glh.sessionManager.GetSessions() 
	var logs []models.Logs	
	for _, session := range sessions {
		log := models.Logs{Name:session.FileName,Id:session.Id,Active:session.Active}
		logs = append(logs,log)
	}
	
	jsonLogs,err := json.Marshal(logs)
	if err != nil{
				
	}
	response.WriteHeader(http.StatusOK)
	response.Write(jsonLogs)		
	return

	
}

type SessionStopHandler struct{
	manager SessionManagerService	
}

func NewSessionStopHandler(mgr SessionManagerService)*SessionStopHandler{
	ssh := &SessionStopHandler{manager:mgr}
	return ssh
}

func (ssh *SessionStopHandler) ServeHTTP(response http.ResponseWriter,request *http.Request){
	
	sessionId := request.PathValue("id")
	err := ssh.manager.StopSession(sessionId)
	if err != nil{
		var sessionManagerError *SessionManagerError
		errors.As(err,&sessionManagerError)
		if sessionManagerError.Code == 4001{
			response.Header().Set("Content-Type","application/json")
			response.Header().Set("X-Content-Type-Options","nosniff")
			stopStatus := &models.StopStatus{Success:false}
			jsonStatus,err := json.Marshal(stopStatus)
			if err != nil{
				http.Error(response,
					   "Internal Server Error",
					    http.StatusInternalServerError)
				return
			}
			response.WriteHeader(http.StatusNotFound)
			response.Write(jsonStatus)
			return 	
		}
		if sessionManagerError.Code == 4009 {
			response.Header().Set("Content-Type","application/json")
			response.Header().Set("X-Content-Type-Options","nosniff")
			stopStatus := &models.StopStatus{Success:false}
			jsonStatus,err := json.Marshal(stopStatus)
			if err != nil{
				http.Error(response,
					   "Internal Server Error",
					    http.StatusInternalServerError)
				return
			}
			response.WriteHeader(http.StatusConflict)
			response.Write(jsonStatus)
			return
	
		}
	}
	response.Header().Set("Content-Type","application/json")
	response.Header().Set("X-Conent-Type-Options","nosniff")
	stopStatus := &models.StopStatus{Success:true}
	jsonStatus,err := json.Marshal(stopStatus)
	if err != nil{
		http.Error(response,"Internal Server Error",http.StatusInternalServerError)
		return 
	}
	response.WriteHeader(http.StatusOK)
	response.Write(jsonStatus)
	
}



type SessionStartHandler struct{
	
	manager SessionManagerService
	randomReader func(b []byte) (int, error)
	timeMaker func()(time.Time)	
}

func NewSessionStartHandler(mgr SessionManagerService) *SessionStartHandler{
	
	ssh := &SessionStartHandler{manager:mgr,randomReader:rand.Read,timeMaker:time.Now}
	return ssh

}

func (ssh *SessionStartHandler) ServeHTTP(response http.ResponseWriter,request *http.Request){

	now := ssh.timeMaker() 
	filePath := now.Format("01_02_06_15_04_05.gpx")			

	randomBytes := make([]byte,16)
	 _,err := ssh.randomReader(randomBytes)

	if err != nil{
			
	}
	id := hex.EncodeToString(randomBytes)
	
	session, err := ssh.manager.StartSession(id,filePath)
		
	if err != nil {
		
		retries := 3
		var sessionManagerError *SessionManagerError
		errors.As(err,&sessionManagerError)
		if sessionManagerError.Code == 2{

			response.Header().Set("Content-Type","application/json")
			response.Header().Set("X-Content-Type-Options","nosniff")
			response.WriteHeader(http.StatusInternalServerError)
			return
		}
		if sessionManagerError.Code == 13 {
			
			response.Header().Set("Content-Type","application/json")
			response.Header().Set("X-Content-Type-Options","nosniff")
			response.WriteHeader(http.StatusInternalServerError)
			return
		}
		if sessionManagerError.Code == 17{
			for attempt := 1 ; attempt < retries && err !=nil; attempt++{
				now = now.Add(1 * time.Second)
				filePath = now.Format("01_02_06_15_04_05.gpx")
				session, err = ssh.manager.StartSession(id,filePath)	
			}
			if err == nil{
				jsonSession, err := json.Marshal(session)
				if err != nil{


				}
	
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				response.WriteHeader(http.StatusCreated)
				response.Write(jsonSession)
				return
	 
			}else{
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				response.WriteHeader(http.StatusConflict)			
				return
			}
		}
		if sessionManagerError.Code == 409{
			retries = 3	
			for attempt := 1 ; attempt < retries && err != nil ; attempt++{
				randomBytes = make([]byte,16)
				_,err = ssh.randomReader(randomBytes)
				id = hex.EncodeToString(randomBytes)
				session, err = ssh.manager.StartSession(id,filePath)	
			}
			if err == nil{
				
				jsonSession, err := json.Marshal(session)
				if err != nil{
					http.Error(response,"Internal Server Error",
						   http.StatusInternalServerError)
					return 


				}
	
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				response.WriteHeader(http.StatusCreated)
				response.Write(jsonSession)
	 			return
			}else{
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				response.WriteHeader(http.StatusConflict)			
				return
			}
				
		}			
	
	}

	jsonSession, err := json.Marshal(session)
	if err != nil{

		http.Error(response,"Internal Server Error",http.StatusInternalServerError)
		return 

	}
	
	response.Header().Set("Content-Type","application/json")
	response.Header().Set("X-Content-Type-Options","nosniff")
	response.WriteHeader(http.StatusCreated)
	response.Write(jsonSession)
	return
}

type SessionRestartHandler struct{
	manager SessionManagerService
}

func NewSessionRestartHandler(manager SessionManagerService)*SessionRestartHandler{
	srh := &SessionRestartHandler{manager:manager}
	return srh
}

func (srh *SessionRestartHandler) ServeHTTP(response http.ResponseWriter,request *http.Request){
	
	sessionId := request.PathValue("id")
	err := srh.manager.RestartSession(sessionId) 
	
	var sessionError *SessionManagerError	
	
	if err != nil{
		if errors.As(err,&sessionError){
			if sessionError.Code == 4001{
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				restartStatus := &models.RestartStatus{Success:false}
				jsonRestartStatus,err := json.Marshal(restartStatus)
				if err != nil{
				
				}
				response.WriteHeader(http.StatusUnauthorized)
				response.Write(jsonRestartStatus)
				return
			}
			if sessionError.Code == 4004 {
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				restartStatus := &models.RestartStatus{Success:false}
				jsonRestartStatus,err := json.Marshal(restartStatus)
				if err != nil{

				}
				response.WriteHeader(http.StatusNotFound)
				response.Write(jsonRestartStatus)
				return
			}	
			if sessionError.Code == 4009 {
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				restartStatus := &models.RestartStatus{Success:true}
				jsonRestartStatus,err := json.Marshal(restartStatus)
				if err != nil {
				
				}
				response.WriteHeader(http.StatusConflict)
				response.Write(jsonRestartStatus)
				return
			}
			if sessionError.Code == 5000 {
				response.Header().Set("Content-Type","application/json")
				response.Header().Set("X-Content-Type-Options","nosniff")
				restartStatus := &models.RestartStatus{Success:false}
				jsonRestartStatus,err := json.Marshal(restartStatus)
				if err != nil {
				
				}
				response.WriteHeader(http.StatusInternalServerError)
				response.Write(jsonRestartStatus)
				return

			}
		}
	}
	
	response.Header().Set("Content-Type","application/json")
	response.Header().Set("X-Content-Type-Options","nosniff")
	restartStatus := &models.RestartStatus{Success:true}
	jsonRestartStatus, err := json.Marshal(restartStatus)
	if err != nil{
		//handle error 
	}
	
	response.WriteHeader(http.StatusAccepted)
	response.Write(jsonRestartStatus)
	return	
}

