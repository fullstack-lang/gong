// generated code - do not edit
package orm

import (
	"errors"
	"fmt"
	"strconv"
	"sync"

	"github.com/fullstack-lang/gong/lib/load/go/db"
)

// Ensure DBLite implements DBInterface
var _ db.DBInterface = &DBLite{}

// DBLite is an in-memory database implementation of DBInterface
type DBLite struct {
	// Mutex to protect shared resources
	mu sync.RWMutex

	// insertion point definitions

	directorytosyncDBs map[uint]*DirectoryToSyncDB

	nextIDDirectoryToSyncDB uint

	directorytouploadDBs map[uint]*DirectoryToUploadDB

	nextIDDirectoryToUploadDB uint

	filetodownloadDBs map[uint]*FileToDownloadDB

	nextIDFileToDownloadDB uint

	filetouploadDBs map[uint]*FileToUploadDB

	nextIDFileToUploadDB uint

	messageDBs map[uint]*MessageDB

	nextIDMessageDB uint
}

// NewDBLite creates a new instance of DBLite
func NewDBLite() *DBLite {
	return &DBLite{
		// insertion point maps init

		directorytosyncDBs: make(map[uint]*DirectoryToSyncDB),

		directorytouploadDBs: make(map[uint]*DirectoryToUploadDB),

		filetodownloadDBs: make(map[uint]*FileToDownloadDB),

		filetouploadDBs: make(map[uint]*FileToUploadDB),

		messageDBs: make(map[uint]*MessageDB),
	}
}

// Create inserts a new record into the database
func (db *DBLite) Create(instanceDB any) (db.DBInterface, error) {
	if instanceDB == nil {
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, instanceDB cannot be nil")
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	switch v := instanceDB.(type) {
	// insertion point create
	case *DirectoryToSyncDB:
		db.nextIDDirectoryToSyncDB++
		v.ID = db.nextIDDirectoryToSyncDB
		db.directorytosyncDBs[v.ID] = v
	case *DirectoryToUploadDB:
		db.nextIDDirectoryToUploadDB++
		v.ID = db.nextIDDirectoryToUploadDB
		db.directorytouploadDBs[v.ID] = v
	case *FileToDownloadDB:
		db.nextIDFileToDownloadDB++
		v.ID = db.nextIDFileToDownloadDB
		db.filetodownloadDBs[v.ID] = v
	case *FileToUploadDB:
		db.nextIDFileToUploadDB++
		v.ID = db.nextIDFileToUploadDB
		db.filetouploadDBs[v.ID] = v
	case *MessageDB:
		db.nextIDMessageDB++
		v.ID = db.nextIDMessageDB
		db.messageDBs[v.ID] = v
	default:
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, unsupported type in Create")
	}
	return db, nil
}

// Unscoped sets the unscoped flag for soft-deletes (not used in this implementation)
func (db *DBLite) Unscoped() (db.DBInterface, error) {
	return db, nil
}

// Model is a placeholder in this implementation
func (db *DBLite) Model(instanceDB any) (db.DBInterface, error) {
	// Not implemented as types are handled directly
	return db, nil
}

// Delete removes a record from the database
func (db *DBLite) Delete(instanceDB any) (db.DBInterface, error) {
	if instanceDB == nil {
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, instanceDB cannot be nil")
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	switch v := instanceDB.(type) {
	// insertion point delete
	case *DirectoryToSyncDB:
		delete(db.directorytosyncDBs, v.ID)
	case *DirectoryToUploadDB:
		delete(db.directorytouploadDBs, v.ID)
	case *FileToDownloadDB:
		delete(db.filetodownloadDBs, v.ID)
	case *FileToUploadDB:
		delete(db.filetouploadDBs, v.ID)
	case *MessageDB:
		delete(db.messageDBs, v.ID)
	default:
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, unsupported type in Delete")
	}
	return db, nil
}

// Save updates or inserts a record into the database
func (db *DBLite) Save(instanceDB any) (db.DBInterface, error) {

	if instanceDB == nil {
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, instanceDB cannot be nil")
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	switch v := instanceDB.(type) {
	// insertion point delete
	case *DirectoryToSyncDB:
		db.directorytosyncDBs[v.ID] = v
		return db, nil
	case *DirectoryToUploadDB:
		db.directorytouploadDBs[v.ID] = v
		return db, nil
	case *FileToDownloadDB:
		db.filetodownloadDBs[v.ID] = v
		return db, nil
	case *FileToUploadDB:
		db.filetouploadDBs[v.ID] = v
		return db, nil
	case *MessageDB:
		db.messageDBs[v.ID] = v
		return db, nil
	default:
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, Save: unsupported type")
	}
}

// Updates modifies an existing record in the database
func (db *DBLite) Updates(instanceDB any) (db.DBInterface, error) {
	if instanceDB == nil {
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, instanceDB cannot be nil")
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	switch v := instanceDB.(type) {
	// insertion point delete
	case *DirectoryToSyncDB:
		if existing, ok := db.directorytosyncDBs[v.ID]; ok {
			*existing = *v
		} else {
			return nil, errors.New("db DirectoryToSync github.com/fullstack-lang/gong/lib/load/go, record not found")
		}
	case *DirectoryToUploadDB:
		if existing, ok := db.directorytouploadDBs[v.ID]; ok {
			*existing = *v
		} else {
			return nil, errors.New("db DirectoryToUpload github.com/fullstack-lang/gong/lib/load/go, record not found")
		}
	case *FileToDownloadDB:
		if existing, ok := db.filetodownloadDBs[v.ID]; ok {
			*existing = *v
		} else {
			return nil, errors.New("db FileToDownload github.com/fullstack-lang/gong/lib/load/go, record not found")
		}
	case *FileToUploadDB:
		if existing, ok := db.filetouploadDBs[v.ID]; ok {
			*existing = *v
		} else {
			return nil, errors.New("db FileToUpload github.com/fullstack-lang/gong/lib/load/go, record not found")
		}
	case *MessageDB:
		if existing, ok := db.messageDBs[v.ID]; ok {
			*existing = *v
		} else {
			return nil, errors.New("db Message github.com/fullstack-lang/gong/lib/load/go, record not found")
		}
	default:
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, unsupported type in Updates")
	}
	return db, nil
}

// Find retrieves all records of a type from the database
func (db *DBLite) Find(instanceDBs any) (db.DBInterface, error) {

	db.mu.RLock()
	defer db.mu.RUnlock()

	switch ptr := instanceDBs.(type) {
	// insertion point find
	case *[]DirectoryToSyncDB:
		*ptr = make([]DirectoryToSyncDB, 0, len(db.directorytosyncDBs))
		for _, v := range db.directorytosyncDBs {
			*ptr = append(*ptr, *v)
		}
		return db, nil
	case *[]DirectoryToUploadDB:
		*ptr = make([]DirectoryToUploadDB, 0, len(db.directorytouploadDBs))
		for _, v := range db.directorytouploadDBs {
			*ptr = append(*ptr, *v)
		}
		return db, nil
	case *[]FileToDownloadDB:
		*ptr = make([]FileToDownloadDB, 0, len(db.filetodownloadDBs))
		for _, v := range db.filetodownloadDBs {
			*ptr = append(*ptr, *v)
		}
		return db, nil
	case *[]FileToUploadDB:
		*ptr = make([]FileToUploadDB, 0, len(db.filetouploadDBs))
		for _, v := range db.filetouploadDBs {
			*ptr = append(*ptr, *v)
		}
		return db, nil
	case *[]MessageDB:
		*ptr = make([]MessageDB, 0, len(db.messageDBs))
		for _, v := range db.messageDBs {
			*ptr = append(*ptr, *v)
		}
		return db, nil
	default:
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, Find: unsupported type")
	}
}

// First retrieves the first record of a type from the database
func (db *DBLite) First(instanceDB any, conds ...any) (db.DBInterface, error) {
	if len(conds) != 1 {
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, Do not process when conds is not a single parameter")
	}

	var i uint64
	var err error

	switch cond := conds[0].(type) {
	case string:
		i, err = strconv.ParseUint(cond, 10, 32) // Base 10, 32-bit unsigned int
		if err != nil {
			return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, conds[0] is not a string number")
		}
	case uint64:
		i = cond
	case uint:
		i = uint64(cond)
	default:
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, conds[0] is not a string or uint64")
	}

	db.mu.RLock()
	defer db.mu.RUnlock()

	switch instanceDB.(type) {
	// insertion point first
	case *DirectoryToSyncDB:
		tmp, ok := db.directorytosyncDBs[uint(i)]

		if !ok {
			return nil, errors.New(fmt.Sprintf("db.First DirectoryToSync Unkown entry %d", i))
		}

		directorytosyncDB, _ := instanceDB.(*DirectoryToSyncDB)
		*directorytosyncDB = *tmp

	case *DirectoryToUploadDB:
		tmp, ok := db.directorytouploadDBs[uint(i)]

		if !ok {
			return nil, errors.New(fmt.Sprintf("db.First DirectoryToUpload Unkown entry %d", i))
		}

		directorytouploadDB, _ := instanceDB.(*DirectoryToUploadDB)
		*directorytouploadDB = *tmp

	case *FileToDownloadDB:
		tmp, ok := db.filetodownloadDBs[uint(i)]

		if !ok {
			return nil, errors.New(fmt.Sprintf("db.First FileToDownload Unkown entry %d", i))
		}

		filetodownloadDB, _ := instanceDB.(*FileToDownloadDB)
		*filetodownloadDB = *tmp

	case *FileToUploadDB:
		tmp, ok := db.filetouploadDBs[uint(i)]

		if !ok {
			return nil, errors.New(fmt.Sprintf("db.First FileToUpload Unkown entry %d", i))
		}

		filetouploadDB, _ := instanceDB.(*FileToUploadDB)
		*filetouploadDB = *tmp

	case *MessageDB:
		tmp, ok := db.messageDBs[uint(i)]

		if !ok {
			return nil, errors.New(fmt.Sprintf("db.First Message Unkown entry %d", i))
		}

		messageDB, _ := instanceDB.(*MessageDB)
		*messageDB = *tmp

	default:
		return nil, errors.New("github.com/fullstack-lang/gong/lib/load/go, Unkown type")
	}

	return db, nil
}
