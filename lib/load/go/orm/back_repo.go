// do not modify, generated file
package orm

import (
	"bufio"
	"bytes"
	"context"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/fullstack-lang/gong/lib/load/go/db"
	"github.com/fullstack-lang/gong/lib/load/go/models"

	/* THIS IS REMOVED BY GONG COMPILER IF TARGET IS gorm
	"github.com/fullstack-lang/gong/lib/load/go/orm/dbgorm"
	THIS IS REMOVED BY GONG COMPILER IF TARGET IS gorm */

	"github.com/tealeg/xlsx/v3"
)

// BackRepoStruct supports callback functions
type BackRepoStruct struct {
	// insertion point for per struct back repo declarations
	BackRepoDirectoryToSync BackRepoDirectoryToSyncStruct

	BackRepoDirectoryToUpload BackRepoDirectoryToUploadStruct

	BackRepoFileToDownload BackRepoFileToDownloadStruct

	BackRepoFileToUpload BackRepoFileToUploadStruct

	BackRepoMessage BackRepoMessageStruct

	CommitFromBackNb uint // records commit increments when performed by the back

	PushFromFrontNb uint // records commit increments when performed by the front

	stage *models.Stage

	// the back repo can broadcast the CommitFromBackNb to all interested subscribers
	rwMutex sync.RWMutex

	subscribersRwMutex sync.RWMutex
	subscribers        []chan int
}

func NewBackRepo(stage *models.Stage, filename string) (backRepo *BackRepoStruct) {

	var db db.DBInterface

	db = NewDBLite()

	/* THIS IS REMOVED BY GONG COMPILER IF TARGET IS gorm
	db = dbgorm.NewDBWrapper(filename, "github_com_fullstack_lang_gong_lib_load_go",
		&DirectoryToSyncDB{},
		&DirectoryToUploadDB{},
		&FileToDownloadDB{},
		&FileToUploadDB{},
		&MessageDB{},
	)
	THIS IS REMOVED BY GONG COMPILER IF TARGET IS gorm */

	backRepo = new(BackRepoStruct)

	// insertion point for per struct back repo declarations
	backRepo.BackRepoDirectoryToSync = BackRepoDirectoryToSyncStruct{
		Map_DirectoryToSyncDBID_DirectoryToSyncPtr: make(map[uint]*models.DirectoryToSync, 0),
		Map_DirectoryToSyncDBID_DirectoryToSyncDB:  make(map[uint]*DirectoryToSyncDB, 0),
		Map_DirectoryToSyncPtr_DirectoryToSyncDBID: make(map[*models.DirectoryToSync]uint, 0),

		db:    db,
		stage: stage,
	}
	backRepo.BackRepoDirectoryToUpload = BackRepoDirectoryToUploadStruct{
		Map_DirectoryToUploadDBID_DirectoryToUploadPtr: make(map[uint]*models.DirectoryToUpload, 0),
		Map_DirectoryToUploadDBID_DirectoryToUploadDB:  make(map[uint]*DirectoryToUploadDB, 0),
		Map_DirectoryToUploadPtr_DirectoryToUploadDBID: make(map[*models.DirectoryToUpload]uint, 0),

		db:    db,
		stage: stage,
	}
	backRepo.BackRepoFileToDownload = BackRepoFileToDownloadStruct{
		Map_FileToDownloadDBID_FileToDownloadPtr: make(map[uint]*models.FileToDownload, 0),
		Map_FileToDownloadDBID_FileToDownloadDB:  make(map[uint]*FileToDownloadDB, 0),
		Map_FileToDownloadPtr_FileToDownloadDBID: make(map[*models.FileToDownload]uint, 0),

		db:    db,
		stage: stage,
	}
	backRepo.BackRepoFileToUpload = BackRepoFileToUploadStruct{
		Map_FileToUploadDBID_FileToUploadPtr: make(map[uint]*models.FileToUpload, 0),
		Map_FileToUploadDBID_FileToUploadDB:  make(map[uint]*FileToUploadDB, 0),
		Map_FileToUploadPtr_FileToUploadDBID: make(map[*models.FileToUpload]uint, 0),

		db:    db,
		stage: stage,
	}
	backRepo.BackRepoMessage = BackRepoMessageStruct{
		Map_MessageDBID_MessagePtr: make(map[uint]*models.Message, 0),
		Map_MessageDBID_MessageDB:  make(map[uint]*MessageDB, 0),
		Map_MessagePtr_MessageDBID: make(map[*models.Message]uint, 0),

		db:    db,
		stage: stage,
	}

	stage.BackRepo = backRepo
	backRepo.stage = stage

	return
}

func (backRepo *BackRepoStruct) GetStage() (stage *models.Stage) {
	stage = backRepo.stage
	return
}

func (backRepo *BackRepoStruct) GetLastCommitFromBackNb() uint {
	return backRepo.CommitFromBackNb
}

func (backRepo *BackRepoStruct) GetLastPushFromFrontNb() uint {
	return backRepo.PushFromFrontNb
}

func (backRepo *BackRepoStruct) IncrementCommitFromBackNb() uint {
	backRepo.CommitFromBackNb = backRepo.CommitFromBackNb + 1

	backRepo.broadcastNbCommitToBack()

	return backRepo.CommitFromBackNb
}

func (backRepo *BackRepoStruct) IncrementPushFromFrontNb() uint {
	if backRepo.stage.OnInitCommitCallback != nil {
		backRepo.stage.OnInitCommitCallback.BeforeCommit(backRepo.stage)
	}
	if backRepo.stage.OnInitCommitFromFrontCallback != nil {
		backRepo.stage.OnInitCommitFromFrontCallback.BeforeCommit(backRepo.stage)
	}
	backRepo.PushFromFrontNb = backRepo.PushFromFrontNb + 1
	return backRepo.CommitFromBackNb
}

// Commit the BackRepoStruct inner variables and link to the database
func (backRepo *BackRepoStruct) Commit(stage *models.Stage) {

	// forbid read of back repo during commit
	backRepo.rwMutex.Lock()

	// insertion point for per struct back repo phase one commit
	backRepo.BackRepoDirectoryToSync.CommitPhaseOne(stage)
	backRepo.BackRepoDirectoryToUpload.CommitPhaseOne(stage)
	backRepo.BackRepoFileToDownload.CommitPhaseOne(stage)
	backRepo.BackRepoFileToUpload.CommitPhaseOne(stage)
	backRepo.BackRepoMessage.CommitPhaseOne(stage)

	// insertion point for per struct back repo phase two commit
	backRepo.BackRepoDirectoryToSync.CommitPhaseTwo(backRepo)
	backRepo.BackRepoDirectoryToUpload.CommitPhaseTwo(backRepo)
	backRepo.BackRepoFileToDownload.CommitPhaseTwo(backRepo)
	backRepo.BackRepoFileToUpload.CommitPhaseTwo(backRepo)
	backRepo.BackRepoMessage.CommitPhaseTwo(backRepo)

	// important to release the mutex before calls to IncrementCommitFromBackNb
	// because it will block otherwise
	backRepo.rwMutex.Unlock()

	backRepo.IncrementCommitFromBackNb()
}

// Checkout the database into the stage
func (backRepo *BackRepoStruct) Checkout(stage *models.Stage) {

	backRepo.rwMutex.Lock()
	defer backRepo.rwMutex.Unlock()
	// insertion point for per struct back repo phase one commit
	backRepo.BackRepoDirectoryToSync.CheckoutPhaseOne()
	backRepo.BackRepoDirectoryToUpload.CheckoutPhaseOne()
	backRepo.BackRepoFileToDownload.CheckoutPhaseOne()
	backRepo.BackRepoFileToUpload.CheckoutPhaseOne()
	backRepo.BackRepoMessage.CheckoutPhaseOne()

	// insertion point for per struct back repo phase two commit
	backRepo.BackRepoDirectoryToSync.CheckoutPhaseTwo(backRepo)
	backRepo.BackRepoDirectoryToUpload.CheckoutPhaseTwo(backRepo)
	backRepo.BackRepoFileToDownload.CheckoutPhaseTwo(backRepo)
	backRepo.BackRepoFileToUpload.CheckoutPhaseTwo(backRepo)
	backRepo.BackRepoMessage.CheckoutPhaseTwo(backRepo)
}

// Backup the BackRepoStruct
func (backRepo *BackRepoStruct) Backup(stage *models.Stage, dirPath string) {
	os.MkdirAll(dirPath, os.ModePerm)

	// insertion point for per struct backup
	backRepo.BackRepoDirectoryToSync.Backup(dirPath)
	backRepo.BackRepoDirectoryToUpload.Backup(dirPath)
	backRepo.BackRepoFileToDownload.Backup(dirPath)
	backRepo.BackRepoFileToUpload.Backup(dirPath)
	backRepo.BackRepoMessage.Backup(dirPath)
}

// Backup in XL the BackRepoStruct
func (backRepo *BackRepoStruct) BackupXL(stage *models.Stage, dirPath string) {
	os.MkdirAll(dirPath, os.ModePerm)

	// open an existing file
	file := xlsx.NewFile()

	// insertion point for per struct backup
	backRepo.BackRepoDirectoryToSync.BackupXL(file)
	backRepo.BackRepoDirectoryToUpload.BackupXL(file)
	backRepo.BackRepoFileToDownload.BackupXL(file)
	backRepo.BackRepoFileToUpload.BackupXL(file)
	backRepo.BackRepoMessage.BackupXL(file)

	var b bytes.Buffer
	writer := bufio.NewWriter(&b)
	file.Write(writer)
	theBytes := b.Bytes()

	filename := filepath.Join(dirPath, "bckp.xlsx")
	err := ioutil.WriteFile(filename, theBytes, 0644)
	if err != nil {
		log.Panic("Cannot write the XL file", err.Error())
	}
}

// Restore the database into the back repo
func (backRepo *BackRepoStruct) Restore(stage *models.Stage, dirPath string) {
	backRepo.stage.Commit()
	backRepo.stage.Reset()
	backRepo.stage.Checkout()

	//
	// restauration first phase (create DB instance with new IDs)
	//

	// insertion point for per struct backup
	backRepo.BackRepoDirectoryToSync.RestorePhaseOne(dirPath)
	backRepo.BackRepoDirectoryToUpload.RestorePhaseOne(dirPath)
	backRepo.BackRepoFileToDownload.RestorePhaseOne(dirPath)
	backRepo.BackRepoFileToUpload.RestorePhaseOne(dirPath)
	backRepo.BackRepoMessage.RestorePhaseOne(dirPath)

	//
	// restauration second phase (reindex pointers with the new ID)
	//

	// insertion point for per struct backup
	backRepo.BackRepoDirectoryToSync.RestorePhaseTwo()
	backRepo.BackRepoDirectoryToUpload.RestorePhaseTwo()
	backRepo.BackRepoFileToDownload.RestorePhaseTwo()
	backRepo.BackRepoFileToUpload.RestorePhaseTwo()
	backRepo.BackRepoMessage.RestorePhaseTwo()

	backRepo.stage.Checkout()
}

// Restore the database into the back repo
func (backRepo *BackRepoStruct) RestoreXL(stage *models.Stage, dirPath string) {

	// clean the stage
	backRepo.stage.Reset()

	// commit the cleaned stage
	backRepo.stage.Commit()

	// open an existing file
	filename := filepath.Join(dirPath, "bckp.xlsx")
	file, err := xlsx.OpenFile(filename)
	_ = file

	if err != nil {
		log.Panic("Cannot read the XL file", err.Error())
	}

	//
	// restauration first phase (create DB instance with new IDs)
	//

	// insertion point for per struct backup
	backRepo.BackRepoDirectoryToSync.RestoreXLPhaseOne(file)
	backRepo.BackRepoDirectoryToUpload.RestoreXLPhaseOne(file)
	backRepo.BackRepoFileToDownload.RestoreXLPhaseOne(file)
	backRepo.BackRepoFileToUpload.RestoreXLPhaseOne(file)
	backRepo.BackRepoMessage.RestoreXLPhaseOne(file)

	// commit the restored stage
	backRepo.stage.Commit()
}

// SubscribeToCommitNb is a function that is called by the front to be notified of new commits
// It returns a channel that will be closed when the connection is closed
//
// The channel is used to propagate the commit number to the front
// This commit number is used by the front to validate the tree after commit.
func (backRepoStruct *BackRepoStruct) SubscribeToCommitNb(ctx context.Context) <-chan int {
	ch := make(chan int)

	backRepoStruct.subscribersRwMutex.Lock()
	backRepoStruct.subscribers = append(backRepoStruct.subscribers, ch)
	backRepoStruct.subscribersRwMutex.Unlock()

	// Goroutine to remove subscriber when context is done
	go func() {
		<-ctx.Done()
		backRepoStruct.unsubscribe(ch)
	}()
	return ch
}

// unsubscribe removes a subscriber's channel from the subscribers slice.
func (backRepoStruct *BackRepoStruct) unsubscribe(ch chan int) {
	backRepoStruct.subscribersRwMutex.Lock()
	defer backRepoStruct.subscribersRwMutex.Unlock()
	for i, subscriber := range backRepoStruct.subscribers {
		if subscriber == ch {
			backRepoStruct.subscribers =
				append(backRepoStruct.subscribers[:i],
					backRepoStruct.subscribers[i+1:]...)
			close(ch) // Close the channel to signal completion
			break
		}
	}
}

func (backRepoStruct *BackRepoStruct) broadcastNbCommitToBack() {
	backRepoStruct.subscribersRwMutex.RLock()
	subscribers := make([]chan int, len(backRepoStruct.subscribers))
	copy(subscribers, backRepoStruct.subscribers)
	backRepoStruct.subscribersRwMutex.RUnlock()

	// if len(subscribers) == 0 {
	// 	log.Println(backRepoStruct.stage.GetType(), backRepoStruct.stage.GetName(), "no subsribers to broadcast to")
	// }

	for _, ch := range subscribers {
		select {
		case ch <- int(backRepoStruct.CommitFromBackNb):
			// Successfully sent commit from back
		default:
			// Subscriber is not ready to receive; skip to avoid blocking
		}
	}
}
