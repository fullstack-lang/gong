// generated code - do not edit
package orm

type BackRepoData struct {
	// insertion point for slices

	DirectoryToSyncAPIs []*DirectoryToSyncAPI

	DirectoryToUploadAPIs []*DirectoryToUploadAPI

	FileToDownloadAPIs []*FileToDownloadAPI

	FileToUploadAPIs []*FileToUploadAPI

	MessageAPIs []*MessageAPI

	// index of the web socket for this stack type (unique among all stack instances)
	GONG__Index int
}

func CopyBackRepoToBackRepoData(backRepo *BackRepoStruct, backRepoData *BackRepoData) {

	// wait till backRepo is written by commit
	backRepo.rwMutex.RLock()
	defer backRepo.rwMutex.RUnlock()

	// insertion point for slices copies
	for _, directorytosyncDB := range backRepo.BackRepoDirectoryToSync.Map_DirectoryToSyncDBID_DirectoryToSyncDB {

		var directorytosyncAPI DirectoryToSyncAPI
		directorytosyncAPI.ID = directorytosyncDB.ID
		directorytosyncAPI.DirectoryToSyncPointersEncoding = directorytosyncDB.DirectoryToSyncPointersEncoding
		directorytosyncDB.CopyBasicFieldsToDirectoryToSync_WOP(&directorytosyncAPI.DirectoryToSync_WOP)

		backRepoData.DirectoryToSyncAPIs = append(backRepoData.DirectoryToSyncAPIs, &directorytosyncAPI)
	}

	for _, directorytouploadDB := range backRepo.BackRepoDirectoryToUpload.Map_DirectoryToUploadDBID_DirectoryToUploadDB {

		var directorytouploadAPI DirectoryToUploadAPI
		directorytouploadAPI.ID = directorytouploadDB.ID
		directorytouploadAPI.DirectoryToUploadPointersEncoding = directorytouploadDB.DirectoryToUploadPointersEncoding
		directorytouploadDB.CopyBasicFieldsToDirectoryToUpload_WOP(&directorytouploadAPI.DirectoryToUpload_WOP)

		backRepoData.DirectoryToUploadAPIs = append(backRepoData.DirectoryToUploadAPIs, &directorytouploadAPI)
	}

	for _, filetodownloadDB := range backRepo.BackRepoFileToDownload.Map_FileToDownloadDBID_FileToDownloadDB {

		var filetodownloadAPI FileToDownloadAPI
		filetodownloadAPI.ID = filetodownloadDB.ID
		filetodownloadAPI.FileToDownloadPointersEncoding = filetodownloadDB.FileToDownloadPointersEncoding
		filetodownloadDB.CopyBasicFieldsToFileToDownload_WOP(&filetodownloadAPI.FileToDownload_WOP)

		backRepoData.FileToDownloadAPIs = append(backRepoData.FileToDownloadAPIs, &filetodownloadAPI)
	}

	for _, filetouploadDB := range backRepo.BackRepoFileToUpload.Map_FileToUploadDBID_FileToUploadDB {

		var filetouploadAPI FileToUploadAPI
		filetouploadAPI.ID = filetouploadDB.ID
		filetouploadAPI.FileToUploadPointersEncoding = filetouploadDB.FileToUploadPointersEncoding
		filetouploadDB.CopyBasicFieldsToFileToUpload_WOP(&filetouploadAPI.FileToUpload_WOP)

		backRepoData.FileToUploadAPIs = append(backRepoData.FileToUploadAPIs, &filetouploadAPI)
	}

	for _, messageDB := range backRepo.BackRepoMessage.Map_MessageDBID_MessageDB {

		var messageAPI MessageAPI
		messageAPI.ID = messageDB.ID
		messageAPI.MessagePointersEncoding = messageDB.MessagePointersEncoding
		messageDB.CopyBasicFieldsToMessage_WOP(&messageAPI.Message_WOP)

		backRepoData.MessageAPIs = append(backRepoData.MessageAPIs, &messageAPI)
	}

}
