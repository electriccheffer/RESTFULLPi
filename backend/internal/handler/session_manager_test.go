package handler_test 

import "testing"
import "path/filepath"
import "crypto/rand"
import "encoding/hex"
import "os"
import "errors"
import "syscall"
import "context"
import "restfulpi/internal/handler"
import "restfulpi/internal/file_operations"
import "restfulpi/internal/models"

func TestSessionManagerSuccess(t *testing.T){
	
	testDir := t.TempDir()
	testReadPath := filepath.Join(testDir,"read.gpx")
	readFile,err := os.Create(testReadPath)
	if err != nil{
		
		t.Errorf("Error creating read file:%s ",testReadPath)
	
	}
	
	
	defer readFile.Close()
	
	fileOpener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(testDir,testReadPath,fileOpener)
	filePath := "09_08_2026_12_33_05.gpx"
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id := hex.EncodeToString(randomBytes)		
	
	session, err := sessionManager.StartSession(id,filePath)
	if err != nil {
		t.Errorf("Error starting session: %s \n",err.Error())
	}
	
	if session.FileName != filePath {
		t.Errorf("Paths do not match. expected:%s got:%s \n",filePath,session.FileName)
	}

	expectedIdLength := 32
	lengthOfId := len(session.Id)
	if expectedIdLength != lengthOfId {
		t.Errorf("Id of incorrect length. Expected:%d Got: %d \n",
								expectedIdLength, lengthOfId)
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

	return nil,os.ErrPermission 
}


func (npo *NoPermissionsOpenerWrite) Create(path string)(file_operations.FileHandle,error){

	return nil,os.ErrPermission	
}

func TestSessionManagerStartSessionNoPermissions(t *testing.T){
	
	testDirectory := t.TempDir()
	readPath := filepath.Join(testDirectory,"read.gpx")
	writePath := filepath.Join(testDirectory) 
	testReadFile, err := os.Create(readPath)
	if err != nil{
		t.Errorf("Error creating read file: %s",err.Error())
	}
	defer testReadFile.Close()
	 
	noPermissionsOpenerWrite := NewNoPermissionsOpenerWrite()
	sessionManager := handler.NewSessionManager(writePath,readPath,noPermissionsOpenerWrite)
	
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id := hex.EncodeToString(randomBytes)
	writeFilePath := "write.gpx"
	_,err = sessionManager.StartSession(id,writeFilePath)
	if err == nil {
		t.Error("No error thrown in no permissions case")
	}
	if err != nil {
		var managerError *handler.SessionManagerError
		
		if errors.As(err,&managerError){
			if managerError.Code != int(syscall.EACCES) {
				t.Errorf("Incorrect error code expected:%d got:%d \n",
									os.ErrPermission,
									managerError.Code)
			}
		}else{t.Error("Error of incorrect type")}		
			
	}
	
	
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

func TestSessionManagerStartSessionNoReadPermissions(t *testing.T){

	testDirectory := t.TempDir()
	readPath := filepath.Join(testDirectory,"read.gpx")
	writePath := filepath.Join(testDirectory) 
	testReadFile, err := os.Create(readPath)
	if err != nil{
		t.Errorf("Error creating read file: %s",err.Error())
	}
	defer testReadFile.Close()
	 
	noPermissionsOpenerRead := NewNoPermissionsOpenerRead()
	sessionManager := handler.NewSessionManager(writePath,readPath,noPermissionsOpenerRead)
	
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id := hex.EncodeToString(randomBytes)
	writeFilePath := "write.gpx"
	_,err = sessionManager.StartSession(id,writeFilePath)
	if err == nil {
		t.Error("No error thrown in no permissions case")
	}
	if err != nil {
		var managerError *handler.SessionManagerError
		
		if errors.As(err,&managerError){
			if managerError.Code != int(syscall.EACCES) {
				t.Errorf("Incorrect error code expected:%d got:%d \n",
									os.ErrPermission,
									managerError.Code)
			}
		}else{t.Error("Error of incorrect type")}		
			
	}
}


type NoExistOpenerWrite struct{}

func NewNoExistOpenerWrite()file_operations.Opener{
	
	neow := &NoExistOpenerWrite{}
	return neow	
}

func (neow *NoExistOpenerWrite) Open(path string)(file_operations.FileHandle,error){
	
	return os.Open(path)
	
}

func (neow *NoExistOpenerWrite) OpenWrite(path string)(file_operations.FileHandle,error){

	return nil,os.ErrNotExist
}

func (neow *NoExistOpenerWrite) Create(path string)(file_operations.FileHandle,error){
	
	return nil,os.ErrNotExist
}

func TestSessionManagerStartSessionNoDirectoryWrite(t *testing.T){
	
	testDirectory := t.TempDir()
	readPath := filepath.Join(testDirectory,"read.gpx")
	writePath := "noexist"
	writeFilePath := "write.gpx"
	readFile,err := os.Create(readPath)
	if err != nil{
	
		t.Errorf("Error Creating read path file: %s",err.Error())
	}
	defer readFile.Close()

	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id := hex.EncodeToString(randomBytes)

	opener := NewNoExistOpenerWrite()
	sessionManager := handler.NewSessionManager(writePath,readPath,opener)
	_,err = sessionManager.StartSession(id,writeFilePath)
	if err == nil {
		t.Error("No error thrown in no existing write path")
	}
	if err != nil {
		
		var managerError *handler.SessionManagerError
		
		if errors.As(err,&managerError) {
			if managerError.Code != int(syscall.ENOENT){
				t.Error(managerError.Error())
				t.Errorf("Incorrect error code expected: %d got: %d",
									syscall.ENOENT,
									managerError.Code)
			}
		}else{t.Error("Error is not of correct type")}
	}
		
}


type NoExistOpenerRead struct{}

func NewNoExistOpenerRead()file_operations.Opener{
	
	neow := &NoExistOpenerRead{}
	return neow	
}

func (neow *NoExistOpenerRead) Open(path string)(file_operations.FileHandle,error){
	
	return nil,os.ErrNotExist
	
}


func (neow *NoExistOpenerRead) OpenWrite(path string)(file_operations.FileHandle,error){
	
	return nil,nil	
}

func (neow *NoExistOpenerRead) Create(path string)(file_operations.FileHandle,error){
	
	return os.Create(path) 
}

func TestSessionManagerStartSessionNoDirectoryRead(t *testing.T){
	
	testDirectory := t.TempDir()
	readPath := "noexist"
	writeFilePath := "write.gpx"

	randomBytes := make([]byte,16)
	_,err := rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id := hex.EncodeToString(randomBytes)

	opener := NewNoExistOpenerRead()
	sessionManager := handler.NewSessionManager(testDirectory,readPath,opener)
	_,err = sessionManager.StartSession(id,writeFilePath)
	if err == nil {
		t.Error("No error thrown in no existing write path")
	}
	if err != nil {
		
		var managerError *handler.SessionManagerError
		
		if errors.As(err,&managerError) {
			if managerError.Code != int(syscall.ENOENT){
				t.Error(managerError.Error())
				t.Errorf("Incorrect error code expected: %d got: %d",
									syscall.ENOENT,
									managerError.Code)
			}
		}else{t.Error("Error is not of correct type")}
	}
		
}

func TestSessionManagerStartSessionIdExists(t *testing.T){

	testDir := t.TempDir()
	testReadPath := filepath.Join(testDir,"read.gpx")
	readFile,err := os.Create(testReadPath)
	if err != nil{
		
		t.Errorf("Error creating read file:%s ",testReadPath)
	
	}

	defer readFile.Close()
	
	fileOpener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(testDir,testReadPath,fileOpener)
	filePath := "09_08_2026_12_33_05.gpx"
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id := hex.EncodeToString(randomBytes)		
	
	session, err := sessionManager.StartSession(id,filePath)
	if err != nil {
		t.Errorf("Error starting session: %s \n",err.Error())
	}
	
	if session.FileName != filePath {
		t.Errorf("Paths do not match. expected:%s got:%s \n",filePath,session.FileName)
	}

	expectedIdLength := 32
	lengthOfId := len(session.Id)
	if expectedIdLength != lengthOfId {
		t.Errorf("Id of incorrect length. Expected:%d Got: %d \n",
								expectedIdLength, lengthOfId)
	}
	
	_,err = sessionManager.StartSession(id,filePath)
	if err != nil {

		var managerError *handler.SessionManagerError
		
		if errors.As(err,&managerError) {
			if managerError.Code != 409{
				t.Error(managerError.Error())
				t.Errorf("Incorrect error code expected: %d got: %d",
									409,
									managerError.Code)
			}
		}else{t.Error("Error was of incorrect type")}
	
	}else{t.Error("Error was not thrown")}	
}


func TestSessionManagerWriteFileAlreadyExists(t *testing.T){

	testDir := t.TempDir()
	testReadPath := filepath.Join(testDir,"read.gpx")
	readFile,err := os.Create(testReadPath)
	if err != nil{
		
		t.Errorf("Error creating read file:%s ",testReadPath)
	
	}
	defer readFile.Close()
	
	fileOpener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(testDir,testReadPath,fileOpener)
	filePath := "09_08_2026_12_33_05.gpx"
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id := hex.EncodeToString(randomBytes)		
	
	session, err := sessionManager.StartSession(id,filePath)
	if err != nil {
		t.Errorf("Error starting session: %s \n",err.Error())
	}
	
	if session.FileName != filePath {
		t.Errorf("Paths do not match. expected:%s got:%s \n",filePath,session.FileName)
	}

	expectedIdLength := 32
	lengthOfId := len(session.Id)
	if expectedIdLength != lengthOfId {
		t.Errorf("Id of incorrect length. Expected:%d Got: %d \n",
								expectedIdLength, lengthOfId)
	}
	randomBytes = make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("Error reading random bytes: %s \n",err.Error())	
	}
	id = hex.EncodeToString(randomBytes)		
	
	_,err = sessionManager.StartSession(id,filePath)
	
	if err != nil {
		
		var managerError *handler.SessionManagerError
		
		if errors.As(err,&managerError) {
			if managerError.Code != int(syscall.EEXIST){
				t.Error(managerError.Error())
				t.Errorf("Incorrect error code expected: %d got: %d",
									int(syscall.EEXIST),	
									managerError.Code)
			}
		}else{t.Error("Error was of incorrect type")}	
		
	}else{t.Error("Error not thrown")}
}


func TestSessionManagerStopSessionSuccess(t *testing.T){

	writePath := t.TempDir()
	readPath := t.TempDir() 
	readPath = filepath.Join(readPath,"readfile")
	
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readPath)
	if err != nil {
		t.Errorf("unexpected error creating file: %s",err.Error())
	}
	
	sessionManager := handler.NewSessionManager(writePath,readPath,fileOpener)
	
	writeFile := "11_10_2026_03_14_00.gpx"
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("unexpected error reading random bytes:%s",err.Error())
	}		
	id := hex.EncodeToString(randomBytes)
	
	session,err := sessionManager.StartSession(id,writeFile)
	if err != nil {
	
		t.Errorf("unexpected error starting session:%s",err.Error())
	}
	
	err = sessionManager.StopSession(session.Id)
	if err != nil{
		var sessionError *handler.SessionManagerError
		errors.As(err,&sessionError)
		t.Errorf("unexpected error stopping session:%s",sessionError.Error())

	}
	
}

func TestStopSessionNotInMap(t *testing.T){
	
	writePath := t.TempDir()
	readPath := t.TempDir() 
	readPath = filepath.Join(readPath,"readfile")
	
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readPath)
	if err != nil {
		t.Errorf("unexpected error creating file: %s",err.Error())
	}
	
	sessionManager := handler.NewSessionManager(writePath,readPath,fileOpener)
	
	writeFile := "11_10_2026_03_14_00.gpx"
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("unexpected error reading random bytes:%s",err.Error())
	}		
	id := hex.EncodeToString(randomBytes)
	
	_,err = sessionManager.StartSession(id,writeFile)
	if err != nil {
	
		t.Errorf("unexpected error starting session:%s",err.Error())
	}
	randomBytes = make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("unexpected error reading random bytes:%s",err.Error())
	}
	id = hex.EncodeToString(randomBytes)
	err = sessionManager.StopSession(id)
	
	if err == nil {
		t.Error("error not thrown")
	}
	var sessionError *handler.SessionManagerError
	errors.As(err,&sessionError)
	if sessionError.Code != 4001{
		t.Errorf("expected error code: %d got: %d",4001,sessionError.Code)
	}
}

func TestSessionManagerStopSessionSessionAlreadyStopped(t *testing.T){

	writePath := t.TempDir()
	readPath := t.TempDir() 
	readPath = filepath.Join(readPath,"readfile")
	
	fileOpener := file_operations.NewFileOpener()
	_,err := fileOpener.Create(readPath)
	if err != nil {
		t.Errorf("unexpected error creating file: %s",err.Error())
	}
	
	sessionManager := handler.NewSessionManager(writePath,readPath,fileOpener)
	
	writeFile := "11_10_2026_03_14_00.gpx"
	randomBytes := make([]byte,16)
	_,err = rand.Read(randomBytes)
	if err != nil {
		t.Errorf("unexpected error reading random bytes:%s",err.Error())
	}		
	id := hex.EncodeToString(randomBytes)
	
	session,err := sessionManager.StartSession(id,writeFile)
	if err != nil {
	
		t.Errorf("unexpected error starting session:%s",err.Error())
	}
	
	err = sessionManager.StopSession(session.Id)
	if err != nil{
		var sessionError *handler.SessionManagerError
		errors.As(err,&sessionError)
		t.Errorf("unexpected error stopping session:%s",sessionError.Error())

	}	
	
	err = sessionManager.StopSession(session.Id)
	if err == nil {
	
		t.Error("error not thrown")	
	}
	
	var sessionError *handler.SessionManagerError
	errors.As(err,&sessionError)
	if sessionError.Code != 4009 {
		t.Errorf("incorrect error thrown expected: %d got: %d",4009 ,sessionError.Code)
	}	
}

func TestSessionManagerRestartSuccess(t *testing.T){
	
	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	readFlags := os.O_CREATE | os.O_RDONLY
	readMode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,readFlags,readMode)
		
	if err != nil {
		t.Errorf("error creating read file: %s",err.Error())
	}	

	writeDir := t.TempDir() 
	writePath := filepath.Join(writeDir,"file.gpx")
	writeFlags := os.O_CREATE | os.O_WRONLY
	writeMode := os.FileMode(0660)
	_,err = os.OpenFile(writePath,writeFlags,writeMode)
	if err != nil{
		t.Errorf("error creating write file: %s",err.Error())
	} 
		
	opener := file_operations.NewFileOpener()
	session := &models.Session{FileName:"file.gpx",
		     Id:"xyz",
		     Active: false,
		   }	
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessionMap := sessionManager.GetSessions()
	sessionMap[session.Id] = session
		
	err = sessionManager.RestartSession(session.Id)
	if err != nil{
		t.Errorf("unexpected error restarting session:%s",err.Error())
	}
	if !session.Active {
		t.Error("session is not active")
	}
	if session.Context == nil{
		t.Error("session context is nil")
	}
	if session.Cancel == nil {
		t.Error("session cancel function is nil")	
	}
}

func TestSessionManagerRestartErrorNotInMap(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	readFlags := os.O_CREATE | os.O_RDONLY
	readMode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,readFlags,readMode)
	
	if err != nil {
		t.Errorf("error creating read file: %s",err.Error())
	}	

	writeDir := t.TempDir() 
	writePath := filepath.Join(writeDir,"file.gpx")
	writeFlags := os.O_CREATE | os.O_WRONLY
	writeMode := os.FileMode(0)
	_,err = os.OpenFile(writePath,writeFlags,writeMode)
	if err != nil{
		t.Errorf("error creating write file: %s",err.Error())
	} 
		
		
	opener := file_operations.NewFileOpener()
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
		
	err = sessionManager.RestartSession("xyz")
	if err == nil{
		t.Error("error not returned")
	}
	var sessionError *handler.SessionManagerError
	if errors.As(err,&sessionError){
		if sessionError.Code != 4004{
			t.Errorf("incorrect error expected:%d got:%d",4004,sessionError.Code)
		}
	}else{
		t.Error("error was not of the correct type")
	}
}

func TestSessionManagerRestartReadFileErrorNoExist(t *testing.T){
	
	writeDir := t.TempDir() 
	writePath := filepath.Join(writeDir,"file.gpx")
	writeFlags := os.O_CREATE | os.O_WRONLY
	writeMode := os.FileMode(0)
	_,err := os.OpenFile(writePath,writeFlags,writeMode)
	if err != nil{
		t.Errorf("error creating write file: %s",err.Error())
	} 
		
	opener := file_operations.NewFileOpener()
	session := &models.Session{FileName:"file.gpx",
		     Id:"xyz",
		     Active: false,
		   }	
	sessionManager := handler.NewSessionManager(writeDir,"noexist",opener)
	sessionMap := sessionManager.GetSessions()
	sessionMap[session.Id] = session
		
	err = sessionManager.RestartSession(session.Id)
	if err == nil{
		t.Error("no error thrown")
	}
	var sessionError *handler.SessionManagerError
	if errors.As(err,&sessionError){
		if sessionError.Code != 4004{
			t.Errorf("incorrect error exptected:%d got:%d", 4004, sessionError.Code)
		}
		if sessionError.Error() != "SessionManagerError 4004: device file does not exist"{
			t.Errorf("incorrect error message expected:%s got:%s", 
					"SessionManagerError 4004: device file does not exist",
							  sessionError.Error())
		}
	}else{
		t.Error("error is of incorrect type")
	}	
	
}



func TestSessionManagerRestartReadFileErrorNoPermissions(t *testing.T){
	
	readDir := t.TempDir()
	writeDir := t.TempDir()
		
	readPath := filepath.Join(readDir,"device")
	writePath := filepath.Join(writeDir,"file.gpx")
	
	opener := file_operations.NewFileOpener()
	_,err := opener.Create(writePath)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}

	_,err = opener.Create(readPath)
	if err != nil {
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}			

	noReadOpener := NewNoPermissionsOpenerRead()
	sessionManager := handler.NewSessionManager(writePath,readDir,noReadOpener)
	session := &models.Session{
			FileName:"file.gpx",
			Id:"xyz",
			Active:false,			
		}
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
	
	err = sessionManager.RestartSession(session.Id)
	if err == nil {

		t.Error("expected error")
	}else{

		var sessionManagerError *handler.SessionManagerError
		if errors.As(err,&sessionManagerError){
			if sessionManagerError.Code != 4001{
				t.Errorf("incorrect error code expected:%d got:%d",
								4001,
								sessionManagerError.Code)
			}	
		}
	}
	
}



func TestSessionManagerSessionRestartFileNoExistError(t *testing.T){

	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	
	writeDir := t.TempDir()
	
	opener := file_operations.NewFileOpener()
	_,err := opener.Create(readPath)
	if err != nil {
		t.Errorf("unexpected error creating read file:%s",err.Error())
	}
	
	session := &models.Session{
		FileName:"file.gpx",
		Id:"xyz",
		Active:false,
	}
	noExistWriteOpener := NewNoExistOpenerWrite()
	sessionManager := handler.NewSessionManager(writeDir,readPath,noExistWriteOpener)
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session
		
	err = sessionManager.RestartSession(session.Id)
	if err == nil {
		t.Error("no error thrown error expected")	
	}else{

		var sessionManagerError *handler.SessionManagerError
		if errors.As(err,&sessionManagerError){
			if sessionManagerError.Code != 4004 {
				t.Errorf("incorrect error code expeceted:%d got:%d",4004,
								sessionManagerError.Code)
			}		
		}else{
			t.Error("error of incorrect type")
		}
	}
}

func TestSessionManagerRestartNoPermissionsWriteFile(t *testing.T){
	
	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	writeDir := t.TempDir()
	writeFile := filepath.Join(writeDir,"file.gpx")
	opener := file_operations.NewFileOpener()
	_,err := opener.Create(readPath)
	if err != nil {
		t.Errorf("unexpected error creating device file:%s",err.Error())
	}
	_,err = opener.Create(writeFile)
	if err != nil {
		t.Errorf("unexpected error creating write file:%s",err.Error())
	}
	
	
	noPermissionsWrite := NewNoPermissionsOpenerWrite()
	sessionManager := handler.NewSessionManager(writeDir,readPath,noPermissionsWrite)
	session := &models.Session{
		FileName:"file.gpx",
		Id:"xyz",
		Active:false,	
	}
	sessions := sessionManager.GetSessions()
	sessions[session.Id] = session 
	err = sessionManager.RestartSession(session.Id)
	if err == nil{
		t.Error("expected error none returned")
	}else{

		var sessionManagerError *handler.SessionManagerError
		if errors.As(err,&sessionManagerError){
			if sessionManagerError.Code != 4001 {
				t.Errorf("incorrect error code expected:%d got:%d",4001,
								sessionManagerError.Code)
			}
		}
	}
}

func TestSessionManagerSessionAlreadyActive(t *testing.T){
	
	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	readFlags := os.O_CREATE | os.O_RDONLY
	readMode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,readFlags,readMode)
		
	if err != nil {
		t.Errorf("error creating read file: %s",err.Error())
	}	

	writeDir := t.TempDir() 
	writePath := filepath.Join(writeDir,"file.gpx")
	writeFlags := os.O_CREATE | os.O_WRONLY
	writeMode := os.FileMode(0660)
	_,err = os.OpenFile(writePath,writeFlags,writeMode)
	if err != nil{
		t.Errorf("error creating write file: %s",err.Error())
	} 
		
	opener := file_operations.NewFileOpener()
	context,cancel := context.WithCancel(context.Background())
	session := &models.Session{FileName:"file.gpx",
		     Id:"xyz",
		     Active: true,
		     Context:context,
		     Cancel:cancel,
		   }	
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessionMap := sessionManager.GetSessions()
	sessionMap[session.Id] = session
		
	err = sessionManager.RestartSession(session.Id)
	if err != nil {
		var sessionManagerError *handler.SessionManagerError
		if errors.As(err,&sessionManagerError){
			if sessionManagerError.Code != 4009{
				t.Errorf("incorrect error code expected:%d got:%d",4009,
								sessionManagerError.Code)
			}
		}
	}else{
		t.Error("error not thrown error was expected")
	}

}

func TestSessionManagerSessionAlreadyActiveNoContext(t *testing.T){
	
	readDir := t.TempDir()
	readPath := filepath.Join(readDir,"device")
	readFlags := os.O_CREATE | os.O_RDONLY
	readMode := os.FileMode(0666)
	_,err := os.OpenFile(readPath,readFlags,readMode)
		
	if err != nil {
		t.Errorf("error creating read file: %s",err.Error())
	}	

	writeDir := t.TempDir() 
	writePath := filepath.Join(writeDir,"file.gpx")
	writeFlags := os.O_CREATE | os.O_WRONLY
	writeMode := os.FileMode(0660)
	_,err = os.OpenFile(writePath,writeFlags,writeMode)
	if err != nil{
		t.Errorf("error creating write file: %s",err.Error())
	} 
		
	opener := file_operations.NewFileOpener()
	session := &models.Session{FileName:"file.gpx",
		     Id:"xyz",
		     Active: false,
		   }	
	sessionManager := handler.NewSessionManager(writeDir,readDir,opener)
	sessionMap := sessionManager.GetSessions()
	sessionMap[session.Id] = session
		
	err = sessionManager.RestartSession(session.Id)
	if err != nil{
		t.Errorf("unexpected error restarting session:%s",err.Error())
	}
	if !session.Active {
		t.Error("session is not active")
	}
	if session.Context == nil{
		t.Error("session context is nil")
	}
	if session.Cancel == nil {
		t.Error("session cancel function is nil")	
	}
}
