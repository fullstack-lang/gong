package models

// FileToDownload is the content that need to be downloaded
type FileToDownload struct {

	//gong:width 600
	Name string

	//gong:text
	//gong:width 600 gong:height 2000
	Base64EncodedContent string
}

type FileToUploadProxy interface {
	OnFileUpload(*FileToUpload) error
}

// FileToUpload is the content that need to be downloaded
// The instance must be created by the back, otherwise the front will not work
type FileToUpload struct {

	//gong:width 600
	Name string

	//gong:text
	//gong:width 600 gong:height 2000
	Base64EncodedContent string

	FileToUploadProxy FileToUploadProxy
}

func (fileToUpload *FileToUpload) OnAfterUpdate(stage *Stage, staged, front *FileToUpload) {

	if fileToUpload.FileToUploadProxy != nil {
		fileToUpload.FileToUploadProxy.OnFileUpload(front)
	}
}

type DirectoryToUploadProxy interface {
	OnDirectoryUpload(*DirectoryToUpload) error
}

// DirectoryToUpload represents a directory selected via showDirectoryPicker or dropped as a folder.
// The instance must be created by the back, otherwise the front will not work.
type DirectoryToUpload struct {

	//gong:width 600
	Name string

	//gong:text
	//gong:width 600 gong:height 2000
	EncodedFiles string

	DirectoryToUploadProxy DirectoryToUploadProxy
}

func (dirToUpload *DirectoryToUpload) OnAfterUpdate(stage *Stage, staged, front *DirectoryToUpload) {
	if dirToUpload.DirectoryToUploadProxy != nil {
		dirToUpload.DirectoryToUploadProxy.OnDirectoryUpload(front)
	}
}

// DirectoryToSync represents files to synchronize in-place inside a FileSystemDirectoryHandle.
type DirectoryToSync struct {

	//gong:width 600
	Name string

	//gong:width 600
	SyncToken string

	//gong:text
	//gong:width 600 gong:height 2000
	EncodedFiles string

	//gong:text
	//gong:width 600 gong:height 2000
	DeletedFiles string
}

// Message is displayed to the user
type Message struct {

	//gong:text
	//gong:width 600 gong:height 2000
	Name string
}
