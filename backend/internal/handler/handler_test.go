package handler_test

import "testing"
import "net/http"
import "net/http/httptest"
import "path/filepath"
import "os"
import "io"
import "bytes"
import "encoding/json"
import "regexp"
import "context"
import "restfulpi/internal/file_operations"
import "restfulpi/internal/models"
import "restfulpi/internal/server"
import "restfulpi/internal/handler"

func TestAngularAppDelivery(t *testing.T){
	
	sessionManager := NewSessionStartSuccess()
	
	router := router.NewRouter(sessionManager)
	buildPath := filepath.Join("..","server","dist","browser","index.html") 	
	expected,err := os.ReadFile(buildPath)
	if err != nil {
		t.Errorf("error reading file:" + err.Error())
	}
	expectedSlice := expected[1:20] 
	request := httptest.NewRequest(http.MethodGet,"/",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)
	
	if response.Code != http.StatusOK {
				
		t.Errorf("status: %d want %d",response.Code,http.StatusOK)
	}

	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("error reading body " + err.Error())
	} 					
	gotSlice := got[1:20]
	if !bytes.Equal(expectedSlice,gotSlice) {

		t.Errorf("the files were not the same")
	}	
}

func TestAngularAppDeliveryFileNotFound(t *testing.T){
	
	sessionManager := NewSessionStartSuccess()
	router := router.NewRouter(sessionManager)
	buildPath := filepath.Join("..","server","dist","browser","index.html")
	expected,err := os.ReadFile(buildPath)
	if err != nil {
		t.Errorf("error reading file:" + err.Error())
	}
	expectedSlice := expected[1:20] 

	request := httptest.NewRequest(http.MethodGet,"/noexist",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)
	if response.Code != http.StatusOK{
			
		t.Errorf("Expected: %d, Got: %d",http.StatusOK,response.Code)
	}
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("error reading body " + err.Error())
	} 					
	gotSlice := got[1:20]
	if !bytes.Equal(expectedSlice,gotSlice) {

		t.Errorf("the files were not the same")
	}
}

func TestAngularAppDeliveryFileIsDirectory(t *testing.T){

	
	sessionManager := NewSessionStartSuccess()
	router := router.NewRouter(sessionManager)
	buildPath := filepath.Join("..","server","dist","browser","index.html")
	expected,err := os.ReadFile(buildPath)
	if err != nil {
		t.Errorf("error reading file:" + err.Error())
	}
	expectedSlice := expected[1:20] 


	request := httptest.NewRequest(http.MethodGet,"/dist",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)
	if response.Code != http.StatusOK{
		t.Errorf("Expected: %d, Got: %d",http.StatusOK,response.Code)
	}

	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("error reading body " + err.Error())
	} 					
	gotSlice := got[1:20]
	if !bytes.Equal(expectedSlice,gotSlice) {

		t.Errorf("the files were not the same")
	}
}

func TestStatusHandler(t *testing.T){

	sessionManager := NewSessionStartSuccess()
	router := router.NewRouter(sessionManager)
	
	request := httptest.NewRequest(http.MethodGet,"/status",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)
	
	expectedStatus := models.Status{Device:"RESTFULPi",Status:"Online"}
	expectedJson,err := json.Marshal(expectedStatus)
	if err != nil{
	
		t.Errorf("Error with encoding expected response " + err.Error())

	}	


	if response.Code != http.StatusOK {
	
		t.Errorf("Expected: %d , Got: %d",http.StatusOK,response.Code )
	}	
	
	got,err := io.ReadAll(response.Body)
	if err != nil{
		
		t.Errorf("Error reading response: " + err.Error())
	
	}
	if !bytes.Equal(expectedJson,got){

		t.Errorf("Expected json was not returned")
	}	
}

func TestGetLogsHandlerEmpty(t *testing.T){
	
	sessionManager := NewSessionStartSuccess()
	
	router := router.NewRouter(sessionManager)
	
	request := httptest.NewRequest(http.MethodGet,"/logs",nil)
	response := httptest.NewRecorder()
	
	router.ServeHTTP(response,request)
	
	got,err := io.ReadAll(response.Body)
	if err != nil{
		t.Errorf("Error reading response:%s " + err.Error())
	}
	
	expectedSize := 0
	 
	var gotLogList []models.Logs
	err = json.Unmarshal(got,&gotLogList)
	if err != nil {
		t.Errorf("Error unmarshaling response: %s",err.Error())
	}
	
	if len(gotLogList) != expectedSize {
		t.Error("Log list not of correct size")
	}
}

type SessionStartSuccess struct{
	sessions map[string]*models.Session
}

func NewSessionStartSuccess() *SessionStartSuccess{
	sss := &SessionStartSuccess{}
	return sss
}

func (sss *SessionStartSuccess) StopSession(id string)error{return nil}

func (sss *SessionStartSuccess) GetSessions()map[string]*models.Session{
	return sss.sessions	
}

func (sss *SessionStartSuccess) RestartSession(id string)error{return nil}

func (sss *SessionStartSuccess) StartSession(id string, filePath string) (*models.Session,error){
	
	session := &models.Session{FileName:filePath,Id:id}
	
	return session,nil
}

func TestSessionStartHandlerSuccess(t *testing.T){

	sessionManager := NewSessionStartSuccess()
	router := router.NewRouter(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)
	
	got,err := io.ReadAll(response.Body)
	
		
	if err != nil {
		t.Errorf("Error reading response:%s " , err.Error())	
	}

	if response.Code != http.StatusCreated{
		t.Errorf("Expected: %d Got: %d",http.StatusCreated,response.Code)
	}

	var session models.Session
	
	err = json.Unmarshal(got,&session)

	if err != nil {

		t.Errorf("Error unmarshaling session object:%s ", err.Error())
	}

	lengthOfId := 32
	if len(session.Id) != lengthOfId {
		t.Errorf("Incorrect length of id. expected: %d got:%d",
			 lengthOfId,len(session.Id))
	}

	fileNamePattern := `^\d{2}_\d{2}_\d{2}_\d{2}_\d{2}_\d{2}\.gpx$`
	regularExpression := regexp.MustCompile(fileNamePattern)
	if !regularExpression.MatchString(session.FileName){
	
		t.Errorf("File name did not match pattern got: %s",session.FileName)

	}
}

type SessionStartNonUniqueId struct{
	retries int
	sessions map[string]*models.Session
}

func (ssnui *SessionStartNonUniqueId)GetSessions()map[string]*models.Session{
	return ssnui.sessions 
}

func NewSessionStartNonUniqueId() *SessionStartNonUniqueId{
	ssnui := &SessionStartNonUniqueId{retries:0}
	return ssnui	
}

func (ssnui *SessionStartNonUniqueId) StartSession(id string, 
					filePath string)(*models.Session,error){
	if ssnui.retries < 4{
		ssnui.retries++ 
		return nil,handler.NewSessionManagerError(
				409,"non-unique id generated for session") 	
	}	
	session := &models.Session{FileName:filePath,Id:id}
	return session,nil
}
func (ssnui *SessionStartNonUniqueId) RestartSession(id string)error{
	return nil
}

func (ssnui *SessionStartNonUniqueId) StopSession(id string)error{return nil}

func TestSessionStartNonUniqueIdErrorReturn(t *testing.T){

	sessionManager := NewSessionStartNonUniqueId()
	router := router.NewRouter(sessionManager)

	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)

	if response.Code != http.StatusConflict {

		t.Errorf("Errror expected in response code got:%d expected:%d",
							response.Code,http.StatusConflict)
	}	
}

type SessionStartNonUniqueIdPasses struct{
	retries int
	sessions map[string]*models.Session
}


func NewSessionStartNonUniqueIdPasses() *SessionStartNonUniqueIdPasses{
	ssnuip := &SessionStartNonUniqueIdPasses{retries:0}
	return ssnuip
}


func (ssnuip *SessionStartNonUniqueIdPasses) GetSessions()map[string]*models.Session{
	return ssnuip.sessions
}

func (ssnuip *SessionStartNonUniqueIdPasses) StartSession(id string,
						filePath string)(*models.Session,error){

	if ssnuip.retries < 2{
		ssnuip.retries++
		return nil,handler.NewSessionManagerError(409,
						"non-unique id generated for session")
	}
	session := &models.Session{FileName:filePath,Id:id}
	return session,nil	
}

func (ssnuip *SessionStartNonUniqueIdPasses) StopSession(id string)error{return nil}

func (ssnuip *SessionStartNonUniqueIdPasses) RestartSession(id string)error{return nil}

func TestSessionStartNonUniqueIdSuccessReturn(t *testing.T){

	sessionManager := NewSessionStartNonUniqueIdPasses()
	router := router.NewRouter(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)
	
	got,err := io.ReadAll(response.Body)
	
		
	if err != nil {
		t.Errorf("Error reading response:%s " , err.Error())	
	}

	if response.Code != http.StatusCreated{
		t.Errorf("Expected: %d Got: %d",http.StatusCreated,response.Code)
	}

	var session models.Session
	
	err = json.Unmarshal(got,&session)

	if err != nil {

		t.Errorf("Error unmarshaling session object:%s \n", err.Error())
	}

	lengthOfId := 32
	if len(session.Id) != lengthOfId {
		t.Errorf("Incorrect length of id. expected: %d got:%d",
			 lengthOfId,len(session.Id))
	}

	fileNamePattern := `^\d{2}_\d{2}_\d{2}_\d{2}_\d{2}_\d{2}\.gpx$`
	regularExpression := regexp.MustCompile(fileNamePattern)
	if !regularExpression.MatchString(session.FileName){
	
		t.Errorf("File name did not match pattern got: %s",session.FileName)

	}
}

type SessionStartNonUniqueFileName struct{

	retries int
	sessions map[string]*models.Session
}


func NewSessionStartNonUniqueFileName()*SessionStartNonUniqueFileName{

	ssnufn := &SessionStartNonUniqueFileName{retries:3}
	return ssnufn
}


func (ssnufn *SessionStartNonUniqueFileName) GetSessions()map[string]*models.Session{
	return ssnufn.sessions
}

func (ssnufn *SessionStartNonUniqueFileName) StartSession(id string,
							fileName string)(*models.Session,error){


	if ssnufn.retries < 2{

		return nil,handler.NewSessionManagerError(17,"non-unique file name")	
	
	}
	return &models.Session{FileName:fileName,Id:id},nil
}

func (ssnufn *SessionStartNonUniqueFileName) StopSession(id string)error{return nil}

func (ssnufn *SessionStartNonUniqueFileName) RestartSession(id string)error{return nil}

func TestSessionStartNonUniqueFileNameSuccessReturn(t *testing.T){
	
	sessionManager := NewSessionStartNonUniqueFileName()
	router := router.NewRouter(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)
	
	got,err := io.ReadAll(response.Body)
	
		
	if err != nil {
		t.Errorf("Error reading response:%s " , err.Error())	
	}

	if response.Code != http.StatusCreated{
		t.Errorf("Expected: %d Got: %d",http.StatusCreated,response.Code)
	}

	var session models.Session
	
	err = json.Unmarshal(got,&session)

	if err != nil {

		t.Errorf("Error unmarshaling session object:%s ", err.Error())
	}

	lengthOfId := 32
	if len(session.Id) != lengthOfId {
		t.Errorf("Incorrect length of id. expected: %d got:%d",
			 lengthOfId,len(session.Id))
	}

	fileNamePattern := `^\d{2}_\d{2}_\d{2}_\d{2}_\d{2}_\d{2}\.gpx$`
	regularExpression := regexp.MustCompile(fileNamePattern)
	if !regularExpression.MatchString(session.FileName){
	
		t.Errorf("File name did not match pattern got: %s",session.FileName)

	}
}

type SessionStartNonUniqueFileNameFail struct{
	retries int
	sessions map[string]*models.Session
}

func NewSessionStartNonUniqueFileNameFail()*SessionStartNonUniqueFileNameFail{
	
	return &SessionStartNonUniqueFileNameFail{retries:0}
}

func (ssnufnf *SessionStartNonUniqueFileNameFail) GetSessions()map[string]*models.Session{
	return ssnufnf.sessions
}

func (ssnufnf *SessionStartNonUniqueFileNameFail) StartSession(id string,
							fileName string) (*models.Session,error) {

	if ssnufnf.retries < 3 {
		ssnufnf.retries++
		return nil,handler.NewSessionManagerError(17,
							"SessionManagerError:non-unique file name")
	}	
	
	session := &models.Session{FileName:fileName,Id:id}
	return session,nil
}

func (ssnufnf *SessionStartNonUniqueFileNameFail) RestartSession(id string)error{return nil}

func (ssnufnf *SessionStartNonUniqueFileNameFail) StopSession(id string)error{return nil}

func TestSessionStartNonUniqueFileNameErrorReturn(t *testing.T){

	sessionManager := NewSessionStartNonUniqueFileNameFail()
	router := router.NewRouter(sessionManager)

	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)

	if response.Code != http.StatusConflict {

		t.Errorf("Errror expected in response code got:%d expected:%d",
							response.Code,http.StatusConflict)
	}	
}

type SessionStartNoWriteDirectory struct{

	sessions map[string]*models.Session
}

func NewSessionStartNoWriteDirectory()*SessionStartNoWriteDirectory{
	return &SessionStartNoWriteDirectory{}
}

func (ssnwd *SessionStartNoWriteDirectory) GetSessions()map[string]*models.Session{
	return ssnwd.sessions
}

func (ssnwd *SessionStartNoWriteDirectory) StartSession(id string,
							fileName string)(*models.Session,error){
	return nil,
		handler.NewSessionManagerError(2,
					"SessionManagerError:write directory eos not exist")
}

func (ssnwd *SessionStartNoWriteDirectory) RestartSession(id string)error{return nil}

func (ssnwd *SessionStartNoWriteDirectory) StopSession(id string)error{return nil}

func TestSessionStartDirectoryDoesNotExist(t *testing.T){

	sessionManager := NewSessionStartNoWriteDirectory()
	router := router.NewRouter(sessionManager)

	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)

	if response.Code != http.StatusInternalServerError {

		t.Errorf("Errror expected in response code got:%d expected:%d",
							response.Code,http.StatusConflict)
	}

}

type SessionStartNoPermissions struct{
	sessions map[string]*models.Session
}


func NewSessionStartNoPermissions() *SessionStartNoPermissions{
	
	return &SessionStartNoPermissions{}	
}

func (ssnp *SessionStartNoPermissions) GetSessions()map[string]*models.Session{
	return ssnp.sessions
}

func (ssnp *SessionStartNoPermissions) StartSession(id string,
						    fileName string)(*models.Session,error){

	return nil,handler.NewSessionManagerError(13,"SessionManagerError:no permissions")
}

func (ssnp *SessionStartNoPermissions) RestartSession(id string)error{return nil}

func (ssnp *SessionStartNoPermissions) StopSession(id string)error{return nil}

func TestSessionStartNoPermissions(t *testing.T){

	sessionManager := NewSessionStartNoPermissions()
	router := router.NewRouter(sessionManager)

	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response,request)

	if response.Code != http.StatusInternalServerError {

		t.Errorf("Errror expected in response code got:%d expected:%d",
							response.Code,http.StatusConflict)
	}

}

type SessionManagerStopSuccess struct{}

func (smss *SessionManagerStopSuccess) StartSession(id string, 
					filePath string)(*models.Session,error){
	return nil,nil
}

func (smss *SessionManagerStopSuccess) StopSession(id string)error{return nil}

func (smss *SessionManagerStopSuccess) GetSessions()map[string]*models.Session{return nil}

func (smss *SessionManagerStopSuccess) RestartSession(id string)error{return nil}

func NewSessionManagerStopSuccess()*SessionManagerStopSuccess{
	ssms := &SessionManagerStopSuccess{}
	return ssms
}

func TestSessionStopSuccess(t *testing.T){

	sessionManager := NewSessionManagerStopSuccess()
	handler := handler.NewSessionStopHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/stop",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	if response.Code != http.StatusOK {
		t.Errorf("status: %d want: %d ",response.Code,http.StatusOK)
	}
	
	got,err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading body: %s",err.Error())
	}
	
	var stopStatus models.StopStatus
	err = json.Unmarshal(got,&stopStatus)
	if err != nil {
		t.Errorf("unexpected error unmarshaling response: %s",err.Error())
	}
	
	if !stopStatus.Success{
		t.Error("expected true, got false")
	}
}

type SessionManagerStopNotInTable struct{}
		
func (smsnit *SessionManagerStopNotInTable) StartSession(id string,
							 filePath string)(*models.Session,error){

	return nil,nil
}

func (smsnit *SessionManagerStopNotInTable) StopSession(id string)error{
	return handler.NewSessionManagerError(4001,"session not in table")		
}

func (smsnit *SessionManagerStopNotInTable) GetSessions()map[string]*models.Session{return nil}

func (smsnit *SessionManagerStopNotInTable) RestartSession(id string)error{return nil}

func NewSessionManagerStopNotInTable()*SessionManagerStopNotInTable{
	smsnit := &SessionManagerStopNotInTable{}
	return smsnit	
}

func TestSessionStopErrorNotInTable(t *testing.T){

	sessionManager := NewSessionManagerStopNotInTable()
	handler := handler.NewSessionStopHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/stop",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	if response.Code != http.StatusNotFound{
		t.Errorf("status: %d want: %d ",response.Code,http.StatusNotFound)
	}
	
	got,err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading body: %s",err.Error())
	}
	
	var stopStatus models.StopStatus
	err = json.Unmarshal(got,&stopStatus)
	if err != nil {
		t.Errorf("unexpected error unmarshaling response: %s",err.Error())
	}
	
	if stopStatus.Success{
		t.Error("expected false, got true")
	}	

}


type SessionManagerStopSessionStopped struct{}
		
func (smsts *SessionManagerStopSessionStopped) StartSession(id string,
							 filePath string)(*models.Session,error){

	return nil,nil
}

func (smsts *SessionManagerStopSessionStopped) StopSession(id string)error{
	return handler.NewSessionManagerError(4009,"session already stopped")		
}

func (smsts *SessionManagerStopSessionStopped) RestartSession(id string)error{return nil}

func (smsts *SessionManagerStopSessionStopped) GetSessions()map[string]*models.Session{return nil}

func NewSessionManagerStopSessionStopped()*SessionManagerStopSessionStopped{
	smsts := &SessionManagerStopSessionStopped{}
	return smsts	
}

func TestSessionStopErrorSessionAlreadyStopped(t *testing.T){

	sessionManager := NewSessionManagerStopSessionStopped()
	handler := handler.NewSessionStopHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/stop",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got,err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading body: %s",err.Error())
	}
	
	if response.Code != http.StatusConflict {
		t.Errorf("incorrect error expected:%d got:%d",http.StatusConflict,response.Code)
	
	}

	var stopStatus models.StopStatus
	err = json.Unmarshal(got,&stopStatus)
	if err != nil {
		t.Errorf("unexpected error unmarshaling response: %s",err.Error())
	}
	
	if stopStatus.Success{
		t.Error("expected false, got true")
	}	
}


type SessionManagerRestartSuccess struct{
	sessions map[string]*models.Session	
}

func NewSessionManagerRestartSuccess()*SessionManagerRestartSuccess{
	sss := &SessionManagerRestartSuccess{}
	return sss
}

func (smrs *SessionManagerRestartSuccess) StartSession(id string,filePath string)(*models.Session,
										  error){
	return nil,nil
}

func (smrs *SessionManagerRestartSuccess) StopSession(id string)error{
	return nil
}

func (smrs *SessionManagerRestartSuccess) GetSessions() map[string]*models.Session{
	return nil
}

func (smrs *SessionManagerRestartSuccess) RestartSession(id string)error{
	return nil
}

func TestSessionRestartHandlerSuccess(t *testing.T){

	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/restart",nil)
	request.SetPathValue("id","xyz")
	manager := NewSessionManagerRestartSuccess()	
	handler := handler.NewSessionRestartHandler(manager)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil{
		t.Errorf("unexpected error reading body: %s",err.Error())
	}
	
	if response.Code != http.StatusAccepted{
		t.Errorf("incorrect response code expected: %d got:%d",
			http.StatusAccepted,
			response.Code)
	}
	
	var restartStatus models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil {
		t.Errorf("unexpected error in unmarshaling:%s",err.Error())
	}
	
	if !restartStatus.Success{
		t.Error("expected true, got false")
	}
	
}

type SessionManagerRestartFailNotInMap struct{
	sessions map[string]*models.Session
}

func NewSessionManagerRestartFailNotInMap()*SessionManagerRestartFailNotInMap{
	smrfnim := &SessionManagerRestartFailNotInMap{}
	return smrfnim
}

func (smrfnim *SessionManagerRestartFailNotInMap) StartSession(id string,
						              filePath string)(*models.Session,
										error){
	return nil,nil
}

func (smrfnim SessionManagerRestartFailNotInMap) RestartSession(id string)error{
	return handler.NewSessionManagerError(4004,"session not in map")	
}

func (smrfnim *SessionManagerRestartFailNotInMap) StopSession(id string)error{
	return nil
}

func (smrfnim *SessionManagerRestartFailNotInMap) GetSessions()map[string]*models.Session{
	return nil	
}

func TestSessionRestartHandlerNotInMap(t *testing.T){
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/restart",nil)
	request.SetPathValue("id","xyz")
	manager := NewSessionManagerRestartFailNotInMap()	
	handler := handler.NewSessionRestartHandler(manager)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil{
		t.Errorf("unexpected error reading body: %s",err.Error())
	}
	
	if response.Code != http.StatusNotFound{
		t.Errorf("incorrect response code expected: %d got:%d",
			http.StatusNotFound,
			response.Code)
	}
	
	var restartStatus models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil {
		t.Errorf("unexpected error in unmarshaling:%s",err.Error())
	}
	if restartStatus.Success{
		t.Error("expected false, got true")
	}
}

type SessionManagerRestartFailAlreadyRunning struct{
	sessions map[string]*models.RestartStatus	
}


func NewSessionManagerRestartFailAlreadyRunning()*SessionManagerRestartFailAlreadyRunning{
	smrfar := &SessionManagerRestartFailAlreadyRunning{}
	return smrfar
}

func (smrfar *SessionManagerRestartFailAlreadyRunning) StartSession(id string,
								 filePath string)(*models.Session,
										error){
	return nil,nil
}

func (smrfar *SessionManagerRestartFailAlreadyRunning) StopSession(id string)error{
	return nil 	
}

func (smrfar *SessionManagerRestartFailAlreadyRunning) RestartSession(id string)error{
	return handler.NewSessionManagerError(4009,"session is already running")	
}

func (smrfar *SessionManagerRestartFailAlreadyRunning) GetSessions()map[string]*models.Session{
	return nil
}

func TestSessionRestartHandlerSessionAlreadyRunning(t *testing.T){
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/restart",nil)
	request.SetPathValue("id","xyz")
	manager := NewSessionManagerRestartFailAlreadyRunning()
	handler := handler.NewSessionRestartHandler(manager)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got,err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading body: %s",err.Error())
	} 
	
	if response.Code != http.StatusConflict {
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusConflict,
								      response.Code)
	}	
	
	var restartStatus models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil {
		t.Errorf("unexpected error in unmarshaling:%s",err.Error())
	}
	
	if !restartStatus.Success{
		t.Error("expected true and go false")
	}
}	

type SessionManagerRestartFailInternalServerError struct{
	sessions map[string]*models.RestartStatus	
}


func
NewSessionManagerRestartFailInternalServerError()*SessionManagerRestartFailInternalServerError{
	smrfar := &SessionManagerRestartFailInternalServerError{}
	return smrfar
}

func 
(smrfar *SessionManagerRestartFailInternalServerError)StartSession(id string,
							filePath string)(*models.Session,error){
	return nil,nil
}

func (smrfar *SessionManagerRestartFailInternalServerError) StopSession(id string)error{
	return nil 	
}

func (smrfar *SessionManagerRestartFailInternalServerError) RestartSession(id string)error{
	return handler.NewSessionManagerError(5000,"error starting session")	
}

func 
(smrfar *SessionManagerRestartFailInternalServerError) GetSessions()map[string]*models.Session{
	return nil
}


func TestSessionRestartHandlerSessionInternalServerError(t *testing.T){

	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/restart",nil)
	request.SetPathValue("id","xyz")
	manager := NewSessionManagerRestartFailInternalServerError()
	handler := handler.NewSessionRestartHandler(manager)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {

		t.Errorf("unexpected error reading body: %s",err.Error())
	}
	if response.Code != http.StatusInternalServerError{
		t.Errorf("incorrect response code expected:%d got:%d",
					http.StatusInternalServerError,response.Code)
	}

	var restartStatus models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil {
		t.Errorf("error unmarshalling response:%s",err.Error())
	}
	
	if restartStatus.Success{
		t.Error("expected false, got true")
	}
}


type SessionManagerRestartUnauthorizedError struct{
	sessions map[string]*models.RestartStatus	
}


func
NewSessionManagerRestartUnauthorized()*SessionManagerRestartUnauthorizedError{
	smrfar := &SessionManagerRestartUnauthorizedError{}
	return smrfar
}

func 
(smrfar *SessionManagerRestartUnauthorizedError)StartSession(id string,
							filePath string)(*models.Session,error){
	return nil,nil
}

func (smrfar *SessionManagerRestartUnauthorizedError) StopSession(id string)error{
	return nil 	
}

func (smrfar *SessionManagerRestartUnauthorizedError) RestartSession(id string)error{
	return handler.NewSessionManagerError(4001,"not authorized")	
}

func 
(smrfar *SessionManagerRestartUnauthorizedError) GetSessions()map[string]*models.Session{
	return nil
}

func TestSessionRestartHandlerNotAuthorized(t *testing.T){
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xzy/restart",nil)
	request.SetPathValue("id","xyz")
	manager := NewSessionManagerRestartUnauthorized()
	handler := handler.NewSessionRestartHandler(manager)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil{

		t.Errorf("unexpected error reading response: %s",err.Error())
	}
	if response.Code != http.StatusUnauthorized {
		t.Errorf("incorrect status code expected:%d got:%d",http.StatusUnauthorized,
								    response.Code)
	}

	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil {
		t.Errorf("unexpected error unmarshalling response: %s",err.Error())
	}
	if restartStatus.Success {

		t.Error("expected false,got true")
	}
}	

func TestSessionRestartIntegrationTestSuccess(t *testing.T){
	
	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"file.gpx")
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,flags,mode)
	if err != nil{
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	_,err = os.OpenFile(writePath,flags,mode)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}
	
	session := &models.Session{
			FileName:"file.gpx",
			Id: "xyz",
			Active:false,}
	opener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusAccepted{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusAccepted,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if !restartStatus.Success{
		t.Error("expected true, got false")
	}
}

func TestSessionRestartIntegrationTestNotInMap(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"file.gpx")
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,flags,mode)
	if err != nil{
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	_,err = os.OpenFile(writePath,flags,mode)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}
	
	opener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(writeDir,readPath,opener)
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusNotFound{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusNotFound,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if restartStatus.Success{
		t.Error("expected false, got true")
	}
}


func TestSessionRestartIntegrationTestNoReadFile(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"file.gpx")
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(writePath,flags,mode)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}
	
	session := &models.Session{
			FileName:"file.gpx",
			Id: "xyz",
			Active:false,}
	opener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(writeDir,readPath,opener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusNotFound{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusNotFound,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if restartStatus.Success{
		t.Error("expected false, got true")
	}
}
	
func TestSessionRestartIntegrationTestNoWriteFile(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,flags,mode)
	if err != nil{
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	
	session := &models.Session{
			FileName:"file.gpx",
			Id: "xyz",
			Active:false,}
	opener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(writeDir,readPath,opener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusNotFound{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusNotFound,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if restartStatus.Success{
		t.Error("expected false, got true")
	}
}

func TestSessionRestartIntegrationSessionActive(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"file.gpx")
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,flags,mode)
	if err != nil{
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	_,err = os.OpenFile(writePath,flags,mode)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}
	
	session := &models.Session{
			FileName:"file.gpx",
			Id: "xyz",
			Active:true,}
	opener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusAccepted{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusAccepted,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if !restartStatus.Success{
		t.Error("expected true, got false")
	}
}

func TestSessionRestartIntegrationSessionActiveWithContext(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"file.gpx")
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,flags,mode)
	if err != nil{
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	_,err = os.OpenFile(writePath,flags,mode)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}

	context, cancel := context.WithCancel(context.Background())
	
	session := &models.Session{
			FileName:"file.gpx",
			Id: "xyz",
			Active:true,
			Context:context,
			Cancel:cancel,}
	opener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusConflict{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusConflict,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if !restartStatus.Success{
		t.Error("expected true, got false")
	}

}

type NoPermissionOpener struct{}

func (npo *NoPermissionOpener) Open(path string)(file_operations.FileHandle,error){
	return nil,os.ErrPermission	
}

func (npo *NoPermissionOpener) OpenWrite(path string)(file_operations.FileHandle,error){

	return nil,nil
}

func (npo *NoPermissionOpener) Create(path string)(file_operations.FileHandle,error){

	return nil,nil
}

func NewNoPermissionOpener()*NoPermissionOpener{
	npo := &NoPermissionOpener{}
	return npo
}

func TestSessionRestartIntegrationNoPermissionsReadFile(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"file.gpx")
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,flags,mode)
	if err != nil{
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	_,err = os.OpenFile(writePath,flags,mode)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}
	
	session := &models.Session{
			FileName:"file.gpx",
			Id: "xyz",
			Active:false,}
	opener := NewNoPermissionOpener() 
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusUnauthorized{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusUnauthorized,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if restartStatus.Success{
		t.Error("expected false, got true")
	}
}
 
type NoWritePermissionOpener struct{}

func (nwpo *NoWritePermissionOpener) Open(path string)(file_operations.FileHandle,error){
	
	return os.Open(path)
}

func (nwpo *NoWritePermissionOpener) OpenWrite(path string)(file_operations.FileHandle,error){
	return nil,os.ErrPermission
}

func (nwpo *NoWritePermissionOpener) Create(path string)(file_operations.FileHandle,error){

	flags := os.O_WRONLY | os.O_APPEND
	mode := os.FileMode(0666)
	file,err := os .OpenFile(path,flags,mode)
	return file,err
}

func NewNoWritePermissionOpener()*NoWritePermissionOpener{

	nwpo := &NoWritePermissionOpener{}
	return nwpo
}

func TestSessionRestartIntegrationNoPermissionsWrite(t *testing.T){
	
	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"file.gpx")
	
	flags := os.O_CREATE
	mode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,flags,mode)
	if err != nil{
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	_,err = os.OpenFile(writePath,flags,mode)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}
	
	session := &models.Session{
			FileName:"file.gpx",
			Id: "xyz",
			Active:false,}
	opener := NewNoWritePermissionOpener()
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	handler := handler.NewSessionRestartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/zyx/restart",nil)
	request.SetPathValue("id","xyz")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response:%s",err.Error())
	}
	if response.Code != http.StatusUnauthorized{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusUnauthorized,
								      response.Code)
	}
	
	var restartStatus *models.RestartStatus
	err = json.Unmarshal(got,&restartStatus)
	if err != nil{
		t.Errorf("unexpected error unmarshaling response:%s",err.Error())
	} 
	
	if restartStatus.Success{
		t.Error("expected false, got true")
	}
}
