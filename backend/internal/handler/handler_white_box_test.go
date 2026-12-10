package handler

import "encoding/hex"
import "crypto/rand"
import "io"
import "testing"
import "time"
import "path/filepath"
import "net/http"
import "net/http/httptest"
import "encoding/json"
import "regexp"
import "os"
import "context"
import "restfulpi/internal/models"
import "restfulpi/internal/file_operations"

func TestGetLogsHandlerNonEmpty(t *testing.T){
	
	id := "1234"
	fileName := "SomeFile.gpx"
	session := &models.Session{FileName:fileName,Id:id}
	sessions := map[string]*models.Session{} 
	sessions[id] = session
	fileOpener := file_operations.NewFileOpener()
	sessionManager := NewSessionManager("NA","NA",fileOpener)
	sessionManager.sessions = sessions
	getLogsHandler := NewGetLogsHandler(sessionManager)	
	request := httptest.NewRequest(http.MethodGet,"/logs",nil)
	response := httptest.NewRecorder()
	getLogsHandler.ServeHTTP(response,request)

	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("Error reading response: %s",err.Error())
	}	
	
	var gotLogList []models.Logs
	err = json.Unmarshal(got,&gotLogList)
	if err != nil {
		t.Errorf("Error Unmarshaling response: %s", err.Error())
	}
	expectedLog := &models.Logs{Name:fileName,Id:id}
	if gotLogList[0].Name != expectedLog.Name {
		t.Error("file names did not match")
	}
	if gotLogList[0].Id != expectedLog.Id {
		t.Error("ids do not match")
	}
	
	

}

func TestSessionHandlerIntegrationSuccessCase(t *testing.T){

	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	readFilePath := filepath.Join(readDirectory,"device")
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readFilePath)
	if err != nil{

		t.Errorf("unexpected error creating read path: %s",err.Error())
	}	

	sessionManager := NewSessionManager(writeDirectory,readFilePath,fileOpener)
	
	handler := NewSessionStartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response: %s",err.Error())
	}
	
	if response.Code != http.StatusCreated {
		t.Errorf("incorrect status code expected:%d got:%d",http.StatusCreated,
								   response.Code)
	}
	
	var session models.Session 
	
	err = json.Unmarshal(got,&session)
	if err != nil {
		t.Errorf("unexpected error unmarshaling response: %s",err.Error())	
	}
	
	fileName := session.FileName
	fileNamePattern := `^\d{2}_\d{2}_\d{2}_\d{2}_\d{2}_\d{2}\.gpx$`	
	regularExpression := regexp.MustCompile(fileNamePattern)
	if !regularExpression.MatchString(fileName){
		t.Errorf("File name did not match the pattern got:%s",fileName)
	}
	
}

func TestSessionStartHandlerIntegrationRedundantIdSuccess(t *testing.T){

	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	readFilePath := filepath.Join(readDirectory,"device")
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readFilePath)
	if err != nil{

		t.Errorf("unexpected error creating read path: %s",err.Error())
	}	

	sessionManager := NewSessionManager(writeDirectory,readFilePath,fileOpener)
		
	handler := NewSessionStartHandler(sessionManager)
	
	nonRandomBytes := make([]byte,16) 
	for i := 0 ; i < 16 ; i++{
		nonRandomBytes[i] = byte(i)
	}
	failedCallCount := 0
	handler.randomReader = func(b []byte)(int,error){
		
		length := len(b)	
		if failedCallCount < 1{
			for i := range length{
				b[i] = byte(i)
			}
			failedCallCount++
			return length,nil
		}
		
		return rand.Read(b)
	}
	id := hex.EncodeToString(nonRandomBytes)
	sessionStandin := &models.Session{}
	sessionManager.sessions[id] = sessionStandin
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading response: %s",err.Error())
	}
	
	if response.Code != http.StatusCreated {
		t.Errorf("incorrect status code expected:%d got:%d",http.StatusCreated,
								   response.Code)
	}
	
	var session models.Session 
	
	err = json.Unmarshal(got,&session)
	if err != nil {
		t.Errorf("unexpected error unmarshaling response: %s",err.Error())	
	}
	
	fileName := session.FileName
	fileNamePattern := `^\d{2}_\d{2}_\d{2}_\d{2}_\d{2}_\d{2}\.gpx$`	
	regularExpression := regexp.MustCompile(fileNamePattern)
	if !regularExpression.MatchString(fileName){
		t.Errorf("File name did not match the pattern got:%s",fileName)
	}


}

func TestSessionStartHandlerIntegrationRedundantIdFailure(t *testing.T){

	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	readFilePath := filepath.Join(readDirectory,"device")
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readFilePath)
	if err != nil{

		t.Errorf("unexpected error creating read path: %s",err.Error())
	}	

	sessionManager := NewSessionManager(writeDirectory,readFilePath,fileOpener)
		
	handler := NewSessionStartHandler(sessionManager)
	
	nonRandomBytes := make([]byte,16) 
	for i := 0 ; i < 16 ; i++{
		nonRandomBytes[i] = byte(i)
	}
	handler.randomReader = func(b []byte)(int,error){
		
		length := len(b)	
		for i := range length{
			b[i] = byte(i)
		}
		return length,nil
		
	}
	id := hex.EncodeToString(nonRandomBytes)
	sessionStandin := &models.Session{}
	sessionManager.sessions[id] = sessionStandin
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	
	if response.Code != http.StatusConflict {
		t.Errorf("incorrect status code expected:%d got:%d",
							http.StatusConflict,
							response.Code)
	}
	
}

func TestSessionStartHandlerIntegrationRedundantFileSucccess(t *testing.T){

	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	readFilePath := filepath.Join(readDirectory,"device")
	
	timeStamp := time.Date(2026,10,21,16,0,0,0,time.UTC)
	badFileName := timeStamp.Format("01_02_06_15_04_05.gpx")
	badWritePath := filepath.Join(writeDirectory,badFileName)	
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readFilePath)
	if err != nil {
		t.Errorf("unexpected error creating read path: %s",err.Error())
	}
	
	_,err = fileOpener.Create(badWritePath)
	if err != nil {
		t.Errorf("unexpected error creating write path: %s",err.Error())
	}
	
	sessionManager := NewSessionManager(writeDirectory,readFilePath,fileOpener)
	handler := NewSessionStartHandler(sessionManager)
	handler.timeMaker = func()(time.Time){
		return timeStamp			
	}
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	
	if response.Code != http.StatusCreated {
		t.Errorf("incorrect status code expected:%d got:%d",
							http.StatusCreated,
							response.Code)
	}
	
	timeStamp = time.Date(2026,10,21,16,0,0,1,time.UTC)
	badFileName = timeStamp.Format("01_02_06_15_04_05.gpx")
	badWritePath = filepath.Join(writeDirectory,badFileName)
	_,err = os.Stat(badWritePath)
	if err != nil {
		t.Errorf("file not created error code: %s",err.Error())
	}
}

func TestSesionStartHandlerIntegrationRedundantFileFailure(t *testing.T){

	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	
	fileOpener := file_operations.NewFileOpener()
	readFilePath := filepath.Join(readDirectory,"device")
	
	timeStampOne := time.Date(2026,10,21,16,0,0,0,time.UTC)
	timeStampTwo := timeStampOne.Add(1 * time.Second)
	timeStampThree := timeStampTwo.Add(1 * time.Second)
	timeStampFour := timeStampThree.Add(1 * time.Second) 

	badFileNameOne := timeStampOne.Format("01_02_06_15_04_05.gpx")
	badFileNameTwo := timeStampTwo.Format("01_02_06_15_04_05.gpx")
	badFileNameThree := timeStampThree.Format("01_02_06_15_04_05.gpx")
	badFileNameFour := timeStampFour.Format("01_02_06_15_04_05.gpx")
	
	badWritePathOne := filepath.Join(writeDirectory,badFileNameOne)
	badWritePathTwo := filepath.Join(writeDirectory,badFileNameTwo)
	badWritePathThree := filepath.Join(writeDirectory,badFileNameThree)
	badWritePathFour := filepath.Join(writeDirectory,badFileNameFour)

	_,err := fileOpener.Create(badWritePathOne)
	if err != nil {
		t.Errorf("unexpected error creating write path: %s",err.Error())
	}
	_,err = fileOpener.Create(badWritePathTwo)
	if err != nil {
		t.Errorf("unexpected error creating write path: %s",err.Error())
	}
	_,err = fileOpener.Create(badWritePathThree)
	if err != nil {
		t.Errorf("unexpected error creating write path: %s",err.Error())
	}
	_,err = fileOpener.Create(badWritePathFour)
	if err != nil {
		t.Errorf("unexpected error creating write path: %s",err.Error())
	}
	
	_,err = fileOpener.Create(readFilePath)
	if err != nil{
		t.Errorf("unexpected error creating read path: %s",err.Error())
	}
	
	numberOfTries := 0
	sessionManager := NewSessionManager(writeDirectory,readFilePath,fileOpener)
	handler := NewSessionStartHandler(sessionManager)
	handler.timeMaker = func()(time.Time){
		switch numberOfTries {
			
			case 0:
				numberOfTries++ 
				return timeStampOne 
			case 1:
				numberOfTries++ 
				return timeStampTwo 
			case 2:
				numberOfTries++ 
				return timeStampThree
			case 3:
				numberOfTries++ 
				return timeStampFour
			
		}
		return timeStampOne
	}
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response,request)
	
	if response.Code != http.StatusConflict {
		t.Errorf("incorrect status code expected:%d got:%d",
							http.StatusConflict,
							response.Code)
	}	
}

func TestSessionStartHandlerIntegrationNoReadPath(t *testing.T){
	
	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	readFilePath := filepath.Join(readDirectory,"device")
			
	fileOpener := file_operations.NewFileOpener()
	
	sessionManager := NewSessionManager(writeDirectory,readFilePath,fileOpener)
	handler := NewSessionStartHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	if response.Code != http.StatusInternalServerError {
		t.Errorf("incorrect status returned expected:%d got:%d",
						http.StatusInternalServerError,response.Code)
	}
}

func TestSessionStartHandlerIntegrationNoWritePath(t *testing.T){

	readDirectory := t.TempDir() 
	writeDirectory := "noexist" 
	readFilePath := filepath.Join(readDirectory,"device")
	
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readFilePath)
	if err != nil {
		t.Errorf("unexpected error creating read path: %s",err.Error())
	}
	sessionManager := NewSessionManager(writeDirectory,readFilePath,fileOpener)
	handler := NewSessionStartHandler(sessionManager)
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	if response.Code != http.StatusInternalServerError {
		t.Errorf("incorrect status returned expected:%d got:%d",
						http.StatusInternalServerError,response.Code)
	}	
}

type NoPermissionsOpenerWrite struct{}

func NewNoPermissionsOpenerWrite()file_operations.Opener{

	npo := &NoPermissionsOpenerWrite{}
	return npo
}

func (npo *NoPermissionsOpenerWrite) Open(path string)(file_operations.FileHandle,error){
	
	return os.Open(path)	
}

func (npo *NoPermissionsOpenerWrite) OpenWrite(path string)(file_operations.FileHandle,error){
	
	return nil, nil	
}

func (npo *NoPermissionsOpenerWrite) Create(path string)(file_operations.FileHandle,error){

	return nil,os.ErrPermission	
}

type NoPermissionsOpenerRead struct{}

func NewNoPermissionsOpenerRead()file_operations.Opener{

	npo := &NoPermissionsOpenerRead{}
	return npo
}

func (npo *NoPermissionsOpenerRead) Open(path string)(file_operations.FileHandle,error){
	
	return nil,os.ErrPermission	
}

func (npo *NoPermissionsOpenerRead) OpenWrite(path string)(file_operations.FileHandle,error){
	return nil,nil
}

func (npo *NoPermissionsOpenerRead) Create(path string)(file_operations.FileHandle,error){

	return os.Create(path)	
}

func TestSessionStartHandlerIntegrationNoPermissionsReadPath(t *testing.T){
	
	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	readFilePath := filepath.Join(readDirectory,"device")
	testFileOpener := NewNoPermissionsOpenerRead() 
	fileOpener := file_operations.NewFileOpener() 
	_,err := fileOpener.Create(readFilePath)
	if err != nil {
		t.Errorf("unexpected error creating read path:%s",err.Error())
	}
		
	sessionManager := NewSessionManager(writeDirectory,readFilePath,testFileOpener)
	handler := NewSessionStartHandler(sessionManager)
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	if response.Code != http.StatusInternalServerError {
		t.Errorf("incorrect status returned expected:%d got:%d",
						http.StatusInternalServerError,response.Code)
	}
}

func TestSessionStartHandlerIntegrationNoPermissionsWritePath(t *testing.T){
	
	readDirectory := t.TempDir()
	writeDirectory := t.TempDir()
	readFilePath := filepath.Join(readDirectory,"device")
	testFileOpener := NewNoPermissionsOpenerWrite() 
	fileOpener := file_operations.NewFileOpener() 
	_,err := fileOpener.Create(readFilePath)
	if err != nil {
		t.Errorf("unexpected error creating read path:%s",err.Error())
	}
		
	sessionManager := NewSessionManager(writeDirectory,readFilePath,testFileOpener)
	handler := NewSessionStartHandler(sessionManager)
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions",nil)
	response := httptest.NewRecorder()
			
	handler.ServeHTTP(response,request)
	if response.Code != http.StatusInternalServerError {
		t.Errorf("incorrect status returned expected:%d got:%d",
						http.StatusInternalServerError,response.Code)
	}
}

func TestSessionStopHandlerIntegrationTestSuccess(t *testing.T){
	
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"write.gpx")
	opener := file_operations.NewFileOpener()
	writeFile, err := opener.Create(writePath)
	if err != nil {
		t.Errorf("unexpected error creating file: %s",err.Error())
	}
	
	
	context, cancel := context.WithCancel(context.Background())
		
	readPipe,writePipe := io.Pipe()
	sessionManager := NewSessionManager(writeDir,writeDir,opener)
	
	go func() {
		defer writePipe.Close()
		validSentence := "$GPRMC,123519.50,A,4807.038,"+
			 "N,01131.000,E,022.4,084.4,210926,003.1,W*40\r\n"
		byteSentence := []byte(validSentence)
		_,_ = writePipe.Write(byteSentence)
	}()
	
	id := "xyz"
	session := &models.Session{FileName:"write.gpx",Id:id,Active:true,Context:context,
				   Cancel:cancel}
	sessionManager.sessions[id] = session
	go sessionManager.readNMEA(context,readPipe,writeFile)
	
	handler := NewSessionStopHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/stop",nil)
	request.SetPathValue("id",id)
	response := httptest.NewRecorder()
	
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading body of response:%s",err.Error())
	}
	if response.Code != http.StatusOK{
		t.Errorf("incorrect response code expected:%d got:%d",http.StatusOK,
									response.Code)		
	}
	
	var stopStatus models.StopStatus
	err = json.Unmarshal(got,&stopStatus)
	if err != nil {		
		t.Errorf("unexpected error in Unmarshal: %s",err.Error())
	}
	
	if !stopStatus.Success{
		t.Errorf("expected stopStatus true, got false")
	} 	
}

func TestSessionStopHandlerIntegrationTestNotInMap(t *testing.T){

	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"write.gpx")
	opener := file_operations.NewFileOpener()
	writeFile, err := opener.Create(writePath)
	if err != nil {
		t.Errorf("unexpected error creating file: %s",err.Error())
	}
	
	
	context, cancel := context.WithCancel(context.Background())
		
	readPipe,writePipe := io.Pipe()
	sessionManager := NewSessionManager(writeDir,writeDir,opener)
	
	go func() {
		defer writePipe.Close()
		validSentence := "$GPRMC,123519.50,A,4807.038,"+
			 "N,01131.000,E,022.4,084.4,210926,003.1,W*40\r\n"
		byteSentence := []byte(validSentence)
		_,_ = writePipe.Write(byteSentence)
	}()
	
	id := "xyz"
	session := &models.Session{FileName:"write.gpx",Id:id,Active:true,Context:context,
				   Cancel:cancel}
	sessionManager.sessions[id] = session
	go sessionManager.readNMEA(context,readPipe,writeFile)
	
	handler := NewSessionStopHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/stop",nil)
	request.SetPathValue("id","xxx")
	response := httptest.NewRecorder()
	
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading body of response:%s",err.Error())
	}
	if response.Code != http.StatusNotFound{
		t.Errorf("incorrect status code returned expected:%d got:%d",response.Code,
									    http.StatusNotFound)
	}
	var stopStatus models.StopStatus
	err = json.Unmarshal(got,&stopStatus)
	if err != nil {
		t.Errorf("unexpected unmarshal error:%s ",err.Error())
	}
	if stopStatus.Success {
		t.Error("expected stopStatus false, got true")
	}
}

func TestSessionStopHandlerIntegrationTestSessionAlreadyStopped(t *testing.T){
	
	writeDir := t.TempDir()
	writePath := filepath.Join(writeDir,"write.gpx")
	opener := file_operations.NewFileOpener()
	writeFile, err := opener.Create(writePath)
	if err != nil {
		t.Errorf("unexpected error creating file: %s",err.Error())
	}
	
	
	context, cancel := context.WithCancel(context.Background())
		
	readPipe,writePipe := io.Pipe()
	sessionManager := NewSessionManager(writeDir,writeDir,opener)
	
	go func() {
		defer writePipe.Close()
		validSentence := "$GPRMC,123519.50,A,4807.038,"+
			 "N,01131.000,E,022.4,084.4,210926,003.1,W*40\r\n"
		byteSentence := []byte(validSentence)
		_,_ = writePipe.Write(byteSentence)
	}()
	
	id := "xyz"
	session := &models.Session{FileName:"write.gpx",Id:id,Active:false,Context:context,
				   Cancel:cancel}
	sessionManager.sessions[id] = session
	go sessionManager.readNMEA(context,readPipe,writeFile)
	
	handler := NewSessionStopHandler(sessionManager)
	
	request := httptest.NewRequest(http.MethodPost,"/logs/sessions/xyz/stop",nil)
	request.SetPathValue("id",id)
	response := httptest.NewRecorder()
	
	handler.ServeHTTP(response,request)
	
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("unexpected error reading body of response:%s",err.Error())
	}
	
	if response.Code != http.StatusConflict{
		t.Errorf("incorrect status code returned expected:%d got:%d",http.StatusConflict,
										response.Code)
	}
	var stopStatus models.StopStatus
	err = json.Unmarshal(got,&stopStatus)
	if err != nil {
		t.Errorf("unexpected unmarshal error: %s",err.Error())
	}
	if stopStatus.Success == true{
		t.Error("expected stop status of false, got true")
	}
}
	
