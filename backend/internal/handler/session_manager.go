package handler

import "syscall"
import "path/filepath"
import "errors"
import "os"
import "context"
import "io"
import "bufio"
import "strings"
import "encoding/xml"
import "sync"
import "restfulpi/internal/models"
import "restfulpi/internal/file_operations"

type SessionManagerService interface{

	StartSession(id string,filePath string) (*models.Session,error)
	StopSession(id string)error
	RestartSession(id string)error
	GetSessions() map[string]*models.Session
	
	} 

type SessionManager struct{
	mu sync.Mutex
	upperWritePath string
	deviceReadPath string
	sessions map[string]*models.Session
	opener file_operations.Opener
	
}

func NewSessionManager(wp string,rp string,op file_operations.Opener)*SessionManager{

	sm := &SessionManager{upperWritePath:wp,
				deviceReadPath:rp,opener:op,
				sessions:make(map[string]*models.Session)}
	return sm
}

func (sm *SessionManager) GetSessions()map[string]*models.Session{
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.sessions
}

func (sm *SessionManager) StartSession(id string, filePath string)(*models.Session,error){
	
	sm.mu.Lock()
	_,exists := sm.sessions[id]
	if exists {
		sm.mu.Unlock()	
		return nil, NewSessionManagerError(409,"Id in session table already exists")

	}	
	defer sm.mu.Unlock()
	reader, err := sm.opener.Open(sm.deviceReadPath)
	if err != nil{
		
		if errors.Is(err,os.ErrPermission){
			return nil, NewSessionManagerError(int(syscall.EACCES),
				   "Permission Denied opening serial file:" + sm.deviceReadPath)
		}
		if errors.Is(err,os.ErrNotExist){
			return nil, NewSessionManagerError(int(syscall.ENOENT),
				    "Serial file does not exist:: " + sm.deviceReadPath)
		}

	}
	
	joinedWriteFilePath := filepath.Join(sm.upperWritePath,filePath)
	destination, err := sm.opener.Create(joinedWriteFilePath)
	if err != nil{
		if errors.Is(err,os.ErrPermission){
			return nil, NewSessionManagerError(int(syscall.EACCES),
				   "Permission Denied creating file: " + joinedWriteFilePath)
		}	
		if errors.Is(err,os.ErrNotExist){
			return nil, NewSessionManagerError(int(syscall.ENOENT),
				    "Directory does not exist: " + joinedWriteFilePath)
		}
		if errors.Is(err,os.ErrExist){
			return nil, NewSessionManagerError(int(syscall.EEXIST),
				    "Write file already exists")
		}
	}
	header := `<?xml version="1.0" encoding="UTF-8"?><gpx version="1.1"
		   creator="RESTFULPi" xmlns="http://www.topografix.com/GPX/1/1"><trk><trkseg>`

	bufferWriter := bufio.NewWriterSize(destination,64*1024)
	_,err = bufferWriter.WriteString(header)


	context,cancel := context.WithCancel(context.Background())
	session := &models.Session{FileName:filePath,Id:id,Active:true,
				   Context:context,Cancel:cancel}
	sm.sessions[id] = session
	go sm.readNMEA(context,reader,destination)	
	return session,nil	
}

func (sm *SessionManager) StopSession(id string)error{
	sm.mu.Lock()
	session,exists := sm.sessions[id]
	if !exists {
		return NewSessionManagerError(4001,"session not in table")	
	}
	if !session.Active{
		return NewSessionManagerError(4009,"session already stopped")
	}
	session.Active = false
	sm.mu.Unlock() 
	session.Cancel()	
	return nil
}

func (sm *SessionManager) RestartSession(id string)error{
	
	sm.mu.Lock()
	defer sm.mu.Unlock()
	session,exists := sm.sessions[id]
	if !exists {
		return NewSessionManagerError(4004,"session is not in the map")
	}
	source, err := sm.opener.Open(sm.deviceReadPath)
	if err != nil{
		
		if errors.Is(err,os.ErrNotExist){
			return NewSessionManagerError(4004,"device file does not exist")
		}
		if errors.Is(err,os.ErrPermission){
			return NewSessionManagerError(4001,"no permissions device file")
		}	
	}	
	
	destinationPath := filepath.Join(sm.upperWritePath,session.FileName)
	destination, err := sm.opener.OpenWrite(destinationPath)
	if err != nil{
		if errors.Is(err,os.ErrNotExist){
			return NewSessionManagerError(4004,"write file does not exist")
		}
		if errors.Is(err,os.ErrPermission){
			return NewSessionManagerError(4001,"write file no permissions")
		}	
	}	
	if session.Active && session.Context != nil {
		return NewSessionManagerError(4009,"session is already active")
	}
	if session.Active && session.Context == nil {
	
		context,cancel := context.WithCancel(context.Background())
		session.Context = context
		session.Cancel = cancel 
		go sm.readNMEA(context,source,destination)
		return nil
	}	
	
		
	
	context,cancel := context.WithCancel(context.Background())
	
	session.Context = context
	session.Cancel = cancel 
	session.Active = true
	
	sm.sessions[session.Id] = session
			
	go sm.readNMEA(context,source,destination)
	
	return nil
}

func (sm *SessionManager) readNMEA(ctx context.Context,
				   source io.Reader,
				   destination io.Writer) error {
	
	reader := bufio.NewReader(source)
	writer := bufio.NewWriterSize(destination,64*1024)
	defer writer.Flush()

	parser := file_operations.NewGPSParser()
	encoder := xml.NewEncoder(writer)
	for {
		select {
			case <- ctx.Done():
				return ctx.Err()
			default:
				line, err := reader.ReadString('\n')
				if err != nil{
					return err
				}
				line = strings.TrimRight(line,"\r\n")
				if strings.HasPrefix(line,"$GPRMC"){
					trackPoint,err := parser.ParseSentence(line)
					if err != nil {
						var parserError *file_operations.GPSParserError 
						if errors.As(err,&parserError){
							continue
						}	
					}	
					err = encoder.Encode(trackPoint)
					if err != nil {
						return err
					}
				}else{
					continue
				}	
						
		}
		
	}
	
}
