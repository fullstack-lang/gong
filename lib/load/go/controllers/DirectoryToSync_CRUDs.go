// generated code - do not edit
package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/fullstack-lang/gong/lib/load/go/models"
	"github.com/fullstack-lang/gong/lib/load/go/orm"
)

// declaration in order to justify use of the models import
var __DirectoryToSync__dummysDeclaration__ models.DirectoryToSync
var _ = __DirectoryToSync__dummysDeclaration__
var __DirectoryToSync_time__dummyDeclaration time.Duration
var _ = __DirectoryToSync_time__dummyDeclaration

var mutexDirectoryToSync sync.Mutex

// An DirectoryToSyncID parameter model.
//
// This is used for operations that want the ID of an order in the path
// swagger:parameters updateDirectoryToSync
type DirectoryToSyncID struct {
	// The ID of the order
	//
	// in: path
	// required: true
	ID int64
}

// DirectoryToSyncInput is a schema that can validate the user’s
// input to prevent us from getting invalid data
// swagger:parameters updateDirectoryToSync
type DirectoryToSyncInput struct {
	// The DirectoryToSync to submit or modify
	// in: body
	DirectoryToSync *orm.DirectoryToSyncAPI
}

// UpdateDirectoryToSync
//
// swagger:route PATCH /directorytosyncs/{ID} directorytosyncs updateDirectoryToSync
//
// # Update a directorytosync
//
// Responses:
// default: genericError
//
//	200: directorytosyncDBResponse
func (controller *Controller) UpdateDirectoryToSync(w http.ResponseWriter, r *http.Request) {

	mutexDirectoryToSync.Lock()
	defer mutexDirectoryToSync.Unlock()

	_values := r.URL.Query()
	stackPath := ""
	if len(_values) >= 1 {
		_nameValues := _values["Name"]
		if len(_nameValues) == 1 {
			stackPath = _nameValues[0]
		}
	}

	backRepo := controller.Map_BackRepos[stackPath]
	if backRepo == nil {
		message := "PATCH Stack github.com/fullstack-lang/gong/lib/load/go, Unkown stack: \"" + stackPath + "\"\n"

		message += "Availabe stack names are:\n"
		for k := range controller.Map_BackRepos {
			message += k + "\n"
		}

		log.Panic(message)
	}
	db := backRepo.BackRepoDirectoryToSync.GetDB()

	// Validate input
	var input orm.DirectoryToSyncAPI
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, H{"error": err.Error()})
		return
	}

	// Get model if exist
	var directorytosyncDB orm.DirectoryToSyncDB

	// fetch the directorytosync
	_, err := db.First(&directorytosyncDB, r.PathValue("id"))

	if err != nil {
		var returnError GenericError
		returnError.Body.Code = http.StatusBadRequest
		returnError.Body.Message = err.Error()
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, returnError.Body)
		return
	}

	// update
	directorytosyncDB.CopyBasicFieldsFromDirectoryToSync_WOP(&input.DirectoryToSync_WOP)
	directorytosyncDB.DirectoryToSyncPointersEncoding = input.DirectoryToSyncPointersEncoding

	db, _ = db.Model(&directorytosyncDB)
	_, err = db.Updates(&directorytosyncDB)
	if err != nil {
		var returnError GenericError
		returnError.Body.Code = http.StatusBadRequest
		returnError.Body.Message = err.Error()
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, returnError.Body)
		return
	}

	// get an instance (not staged) from DB instance, and call callback function
	directorytosyncNew := new(models.DirectoryToSync)
	directorytosyncDB.CopyBasicFieldsToDirectoryToSync(directorytosyncNew)

	// redeem pointers
	directorytosyncDB.DecodePointers(backRepo, directorytosyncNew)

	// get stage instance from DB instance, and call callback function
	directorytosyncOld := backRepo.BackRepoDirectoryToSync.Map_DirectoryToSyncDBID_DirectoryToSyncPtr[directorytosyncDB.ID]
	if directorytosyncOld != nil {
		backRepo.GetStage().OnAfterUpdateFromFront(directorytosyncOld, directorytosyncNew)
	}

	// an UPDATE generates a back repo commit increase
	// (this will be improved with implementation of unit of work design pattern)
	// in some cases, with the marshalling of the stage, this operation might
	// generates a checkout
	backRepo.IncrementPushFromFrontNb()

	// return status OK with the marshalling of the the directorytosyncDB
	writeJSON(w, http.StatusOK, directorytosyncDB)
}
