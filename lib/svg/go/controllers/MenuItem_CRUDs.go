// generated code - do not edit
package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/fullstack-lang/gong/lib/svg/go/models"
	"github.com/fullstack-lang/gong/lib/svg/go/orm"
)

// declaration in order to justify use of the models import
var __MenuItem__dummysDeclaration__ models.MenuItem
var _ = __MenuItem__dummysDeclaration__
var __MenuItem_time__dummyDeclaration time.Duration
var _ = __MenuItem_time__dummyDeclaration

var mutexMenuItem sync.Mutex

// An MenuItemID parameter model.
//
// This is used for operations that want the ID of an order in the path
// swagger:parameters updateMenuItem
type MenuItemID struct {
	// The ID of the order
	//
	// in: path
	// required: true
	ID int64
}

// MenuItemInput is a schema that can validate the user’s
// input to prevent us from getting invalid data
// swagger:parameters updateMenuItem
type MenuItemInput struct {
	// The MenuItem to submit or modify
	// in: body
	MenuItem *orm.MenuItemAPI
}

// UpdateMenuItem
//
// swagger:route PATCH /menuitems/{ID} menuitems updateMenuItem
//
// # Update a menuitem
//
// Responses:
// default: genericError
//
//	200: menuitemDBResponse
func (controller *Controller) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {

	mutexMenuItem.Lock()
	defer mutexMenuItem.Unlock()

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
		message := "PATCH Stack github.com/fullstack-lang/gong/lib/svg/go, Unkown stack: \"" + stackPath + "\"\n"

		message += "Availabe stack names are:\n"
		for k := range controller.Map_BackRepos {
			message += k + "\n"
		}

		log.Panic(message)
	}
	db := backRepo.BackRepoMenuItem.GetDB()

	// Validate input
	var input orm.MenuItemAPI
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, H{"error": err.Error()})
		return
	}

	// Get model if exist
	var menuitemDB orm.MenuItemDB

	// fetch the menuitem
	_, err := db.First(&menuitemDB, r.PathValue("id"))

	if err != nil {
		var returnError GenericError
		returnError.Body.Code = http.StatusBadRequest
		returnError.Body.Message = err.Error()
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, returnError.Body)
		return
	}

	// update
	menuitemDB.CopyBasicFieldsFromMenuItem_WOP(&input.MenuItem_WOP)
	menuitemDB.MenuItemPointersEncoding = input.MenuItemPointersEncoding

	db, _ = db.Model(&menuitemDB)
	_, err = db.Updates(&menuitemDB)
	if err != nil {
		var returnError GenericError
		returnError.Body.Code = http.StatusBadRequest
		returnError.Body.Message = err.Error()
		log.Println(err.Error())
		writeJSON(w, http.StatusBadRequest, returnError.Body)
		return
	}

	// get an instance (not staged) from DB instance, and call callback function
	menuitemNew := new(models.MenuItem)
	menuitemDB.CopyBasicFieldsToMenuItem(menuitemNew)

	// redeem pointers
	menuitemDB.DecodePointers(backRepo, menuitemNew)

	// get stage instance from DB instance, and call callback function
	menuitemOld := backRepo.BackRepoMenuItem.Map_MenuItemDBID_MenuItemPtr[menuitemDB.ID]
	if menuitemOld != nil {
		backRepo.GetStage().OnAfterUpdateFromFront(menuitemOld, menuitemNew)
	}

	// an UPDATE generates a back repo commit increase
	// (this will be improved with implementation of unit of work design pattern)
	// in some cases, with the marshalling of the stage, this operation might
	// generates a checkout
	backRepo.IncrementPushFromFrontNb()

	// return status OK with the marshalling of the the menuitemDB
	writeJSON(w, http.StatusOK, menuitemDB)
}
