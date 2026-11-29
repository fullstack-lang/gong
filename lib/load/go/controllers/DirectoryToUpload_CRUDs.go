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
var __DirectoryToUpload__dummysDeclaration__ models.DirectoryToUpload
var _ = __DirectoryToUpload__dummysDeclaration__
var __DirectoryToUpload_time__dummyDeclaration time.Duration
var _ = __DirectoryToUpload_time__dummyDeclaration

var mutexDirectoryToUpload sync.Mutex

// An DirectoryToUploadID parameter model.
//
// This is used for operations that want the ID of an order in the path
// swagger:parameters updateDirectoryToUpload
type DirectoryToUploadID struct {
	// The ID of the order
	//
	// in: path
	// required: true
	ID int64
}

// DirectoryToUploadInput is a schema that can validate the user’s
// input to prevent us from getting invalid data
// swagger:parameters updateDirectoryToUpload
type DirectoryToUploadInput struct {
	// The DirectoryToUpload to submit or modify
	// in: body
	DirectoryToUpload *orm.DirectoryToUploadAPI
}

// UpdateDirectoryToUpload
//
// swagger:route PATCH /directorytouploads/{ID} directorytouploads updateDirectoryToUpload
//
// # Update a directorytoupload
//
// Responses:
// default: genericError
//
//	200: directorytouploadDBResponse
func (controller *Controller) UpdateDirectoryToUpload(w http.ResponseWriter, r *http.Request) {

	mutexDirectoryToUpload.Lock()
	defer mutexDirectoryToUpload.Unlock()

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
	db := backRepo.BackRepoDirectoryToUpload.GetDB()

	// Validate input
	var input orm.DirectoryToUploadAPI
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, H{"error": err.Error()})
		return
	}

	// Get model if exist
	var directorytouploadDB orm.DirectoryToUploadDB

	// fetch the directorytoupload
	_, err := db.First(&directorytouploadDB, r.PathValue("id"))

	if err != nil {
		var returnError GenericError
		returnError.Body.Code = http.StatusBadRequest
		returnError.Body.Message = err.Error()
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, returnError.Body)
		return
	}

	// update
	directorytouploadDB.CopyBasicFieldsFromDirectoryToUpload_WOP(&input.DirectoryToUpload_WOP)
	directorytouploadDB.DirectoryToUploadPointersEncoding = input.DirectoryToUploadPointersEncoding

	db, _ = db.Model(&directorytouploadDB)
	_, err = db.Updates(&directorytouploadDB)
	if err != nil {
		var returnError GenericError
		returnError.Body.Code = http.StatusBadRequest
		returnError.Body.Message = err.Error()
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, returnError.Body)
		return
	}

	// get an instance (not staged) from DB instance, and call callback function
	directorytouploadNew := new(models.DirectoryToUpload)
	directorytouploadDB.CopyBasicFieldsToDirectoryToUpload(directorytouploadNew)

	// redeem pointers
	directorytouploadDB.DecodePointers(backRepo, directorytouploadNew)

	// get stage instance from DB instance, and call callback function
	directorytouploadOld := backRepo.BackRepoDirectoryToUpload.Map_DirectoryToUploadDBID_DirectoryToUploadPtr[directorytouploadDB.ID]
	if directorytouploadOld != nil {
		backRepo.GetStage().OnAfterUpdateFromFront(directorytouploadOld, directorytouploadNew)
	}

	// an UPDATE generates a back repo commit increase
	// (this will be improved with implementation of unit of work design pattern)
	// in some cases, with the marshalling of the stage, this operation might
	// generates a checkout
	backRepo.IncrementPushFromFrontNb()

	// return status OK with the marshalling of the the directorytouploadDB
	writeJSON(w, http.StatusOK, directorytouploadDB)
}
