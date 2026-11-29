// generated code - do not edit
package models

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
)

var (
	__GongSliceTemplate_time__dummyDeclaration time.Duration
	_                                          = __GongSliceTemplate_time__dummyDeclaration
)

// ComputeReverseMaps computes the reverse map, for all intances, for all slice to pointers field
// Its complexity is in O(n)O(p) where p is the number of pointers
func (stage *Stage) ComputeReverseMaps() {
	// insertion point per named struct
	// end of insertion point per named struct
}

func (stage *Stage) GetInstances() (res []GongstructIF) {
	// insertion point per named struct
	res = __gong__appendInstances(res, stage.DirectoryToSyncs)

	res = __gong__appendInstances(res, stage.DirectoryToUploads)

	res = __gong__appendInstances(res, stage.FileToDownloads)

	res = __gong__appendInstances(res, stage.FileToUploads)

	res = __gong__appendInstances(res, stage.Messages)

	return
}

// insertion point per named struct
func (directorytosync *DirectoryToSync) GongCopy() GongstructIF {
	newInstance := new(DirectoryToSync)
	directorytosync.GongCopyBasicFields(newInstance)
	return newInstance
}

func (directorytoupload *DirectoryToUpload) GongCopy() GongstructIF {
	newInstance := new(DirectoryToUpload)
	directorytoupload.GongCopyBasicFields(newInstance)
	return newInstance
}

func (filetodownload *FileToDownload) GongCopy() GongstructIF {
	newInstance := new(FileToDownload)
	filetodownload.GongCopyBasicFields(newInstance)
	return newInstance
}

func (filetoupload *FileToUpload) GongCopy() GongstructIF {
	newInstance := new(FileToUpload)
	filetoupload.GongCopyBasicFields(newInstance)
	return newInstance
}

func (message *Message) GongCopy() GongstructIF {
	newInstance := new(Message)
	message.GongCopyBasicFields(newInstance)
	return newInstance
}

// insertion point per named struct
func (directorytosync *DirectoryToSync) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, directorytosync)
}

func (directorytoupload *DirectoryToUpload) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, directorytoupload)
}

func (filetodownload *FileToDownload) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, filetodownload)
}

func (filetoupload *FileToUpload) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, filetoupload)
}

func (message *Message) GongGetUUID(stage *Stage) string {
	return __gong__getUUID(stage, message)
}


type GongstructDiffable[T any] interface {
	GongstructPtr
	GongMarshallIdentifier(stage *Stage) string
	GongMarshallUnstaging(stage *Stage) string
	GongMarshallAllFields(stage *Stage) (string, string)
	GongReconstructPointersFromInstances(stage *Stage)
	GongDiff(stage *Stage, other T) []string
}

func computeCommitsForType[T GongstructDiffable[T]](
	stage *Stage,
	stagedInstances map[T]struct{},
	stagedOrder map[T]uint,
	referenceInstances map[T]T,
	referenceOrder *map[T]uint,
	instancesMap map[T]T,
	newInstancesSlice *[]string,
	fieldsEditSlice *[]string,
	deletedInstancesSlice *[]string,
	newInstancesReverseSlice *[]string,
	fieldsEditReverseSlice *[]string,
	deletedInstancesReverseSlice *[]string,
	lenNewInstances *int,
	lenDeletedInstances *int,
	lenModifiedInstances *int,
) {
	var newInstances []T
	var deletedInstances []T

	// parse all staged instances and check if they have a reference
	for instance := range stagedInstances {
		if ref, ok := referenceInstances[instance]; !ok {
			newInstances = append(newInstances, instance)
			*newInstancesSlice = append(*newInstancesSlice, instance.GongMarshallIdentifier(stage))
			if *referenceOrder == nil {
				*referenceOrder = make(map[T]uint)
			}
			(*referenceOrder)[instance] = stagedOrder[instance]
			*newInstancesReverseSlice = append(*newInstancesReverseSlice, instance.GongMarshallUnstaging(stage))
			fieldInitializers, pointersInitializations := instance.GongMarshallAllFields(stage)
			*fieldsEditSlice = append(*fieldsEditSlice, fieldInitializers+pointersInitializations)
		} else {
			stagedOrder[ref] = stagedOrder[instance]
			ref.GongReconstructPointersFromInstances(stage) // reconstruct ref with pointers from the stage
			diffs := instance.GongDiff(stage, ref)
			reverseDiffs := ref.GongDiff(stage, instance)
			if len(diffs) > 0 {
				var fieldsEdit string
				if instance.GetName() != "" {
					fieldsEdit += fmt.Sprintf("\n\t// %s", instance.GetName())
				} else {
					fieldsEdit += "\n\t//"
				}
				for _, diff := range diffs {
					fieldsEdit += diff
				}
				*fieldsEditSlice = append(*fieldsEditSlice, fieldsEdit)
				for _, reverseDiff := range reverseDiffs {
					*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, reverseDiff)
				}
				*lenModifiedInstances++
			}
		}
	}

	// parse all reference instances and check if they are still staged
	for _, ref := range referenceInstances {
		instance := instancesMap[ref] // get the instance corresponding to the reference
		if _, ok := stagedInstances[instance]; !ok { // if the instance is not staged anymore, it means it has been unstaged
			deletedInstances = append(deletedInstances, ref)
			*deletedInstancesSlice = append(*deletedInstancesSlice, ref.GongMarshallUnstaging(stage))
			*deletedInstancesReverseSlice = append(*deletedInstancesReverseSlice, ref.GongMarshallIdentifier(stage))
			fieldInitializers, pointersInitializations := ref.GongMarshallAllFields(stage)
			*fieldsEditReverseSlice = append(*fieldsEditReverseSlice, fieldInitializers+pointersInitializations)
		}
	}

	*lenNewInstances += len(newInstances)
	*lenDeletedInstances += len(deletedInstances)
}

func (stage *Stage) ComputeForwardAndBackwardCommits() {
	var lenNewInstances int
	var lenModifiedInstances int
	var lenDeletedInstances int

	var newInstancesSlice []string
	var fieldsEditSlice []string
	var deletedInstancesSlice []string

	var newInstancesReverseSlice []string
	var fieldsEditReverseSlice []string
	var deletedInstancesReverseSlice []string

	// first clean the staging area to remove non staged instances
	// from pointers fields and slices of pointers fields
	stage.Clean()

	// insertion point per named struct
	computeCommitsForType(
		stage,
		stage.DirectoryToSyncs,
		stage.DirectoryToSync_stagedOrder,
		stage.DirectoryToSyncs_reference,
		&stage.DirectoryToSyncs_referenceOrder,
		stage.DirectoryToSyncs_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.DirectoryToUploads,
		stage.DirectoryToUpload_stagedOrder,
		stage.DirectoryToUploads_reference,
		&stage.DirectoryToUploads_referenceOrder,
		stage.DirectoryToUploads_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.FileToDownloads,
		stage.FileToDownload_stagedOrder,
		stage.FileToDownloads_reference,
		&stage.FileToDownloads_referenceOrder,
		stage.FileToDownloads_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.FileToUploads,
		stage.FileToUpload_stagedOrder,
		stage.FileToUploads_reference,
		&stage.FileToUploads_referenceOrder,
		stage.FileToUploads_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)
	computeCommitsForType(
		stage,
		stage.Messages,
		stage.Message_stagedOrder,
		stage.Messages_reference,
		&stage.Messages_referenceOrder,
		stage.Messages_instance,
		&newInstancesSlice,
		&fieldsEditSlice,
		&deletedInstancesSlice,
		&newInstancesReverseSlice,
		&fieldsEditReverseSlice,
		&deletedInstancesReverseSlice,
		&lenNewInstances,
		&lenDeletedInstances,
		&lenModifiedInstances,
	)

	if lenNewInstances > 0 || lenDeletedInstances > 0 || lenModifiedInstances > 0 {

		// sort the stmt to have reproductible forward/backward commit
		sort.Strings(newInstancesSlice)
		newInstancesStmt := strings.Join(newInstancesSlice, "")
		sort.Strings(fieldsEditSlice)
		fieldsEditStmt := strings.Join(fieldsEditSlice, "")
		sort.Strings(deletedInstancesSlice)
		deletedInstancesStmt := strings.Join(deletedInstancesSlice, "")

		sort.Strings(newInstancesReverseSlice)
		newInstancesReverseStmt := strings.Join(newInstancesReverseSlice, "")
		sort.Strings(fieldsEditReverseSlice)
		fieldsEditReverseStmt := strings.Join(fieldsEditReverseSlice, "")
		sort.Strings(deletedInstancesReverseSlice)
		deletedInstancesReverseStmt := strings.Join(deletedInstancesReverseSlice, "")

		forwardCommit := newInstancesStmt + fieldsEditStmt + deletedInstancesStmt
		forwardCommit += "\n\tstage.Commit()"
		stage.AppendForwardCommit(forwardCommit)

		backwardCommit := deletedInstancesReverseStmt + fieldsEditReverseStmt + newInstancesReverseStmt
		backwardCommit += "\n\tstage.Commit()"
		// append to the end of the backward commits slice
		stage.AppendBackwardCommit(backwardCommit)
		stage.SetModified(true)
	} else {
		stage.SetModified(false)
	}
}

// ComputeReferenceAndOrders will creates a deep copy of each of the staged elements
func (stage *Stage) ComputeReferenceAndOrders() {
	// insertion point per named struct
	__gong__computeReferencePass1(stage, stage.DirectoryToSyncs, &stage.DirectoryToSyncs_reference, &stage.DirectoryToSyncs_referenceOrder, &stage.DirectoryToSyncs_instance)

	__gong__computeReferencePass1(stage, stage.DirectoryToUploads, &stage.DirectoryToUploads_reference, &stage.DirectoryToUploads_referenceOrder, &stage.DirectoryToUploads_instance)

	__gong__computeReferencePass1(stage, stage.FileToDownloads, &stage.FileToDownloads_reference, &stage.FileToDownloads_referenceOrder, &stage.FileToDownloads_instance)

	__gong__computeReferencePass1(stage, stage.FileToUploads, &stage.FileToUploads_reference, &stage.FileToUploads_referenceOrder, &stage.FileToUploads_instance)

	__gong__computeReferencePass1(stage, stage.Messages, &stage.Messages_reference, &stage.Messages_referenceOrder, &stage.Messages_instance)

	// insertion point per named struct
	__gong__computeReferencePass2(stage.DirectoryToSyncs, stage.DirectoryToSyncs_reference, stage)

	__gong__computeReferencePass2(stage.DirectoryToUploads, stage.DirectoryToUploads_reference, stage)

	__gong__computeReferencePass2(stage.FileToDownloads, stage.FileToDownloads_reference, stage)

	__gong__computeReferencePass2(stage.FileToUploads, stage.FileToUploads_reference, stage)

	__gong__computeReferencePass2(stage.Messages, stage.Messages_reference, stage)

	stage.recomputeOrders()
}

// GongGetOrder returns the order of the instance in the staging area
// This order is set at staging time, and reflects the order of creation of the instances
// in the staging area
// It is used when rendering slices of GongstructIF to keep a deterministic order
// which is important for frontends such as web frontends
// to avoid unnecessary re-renderings
// insertion point per named struct
func (directorytosync *DirectoryToSync) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DirectoryToSync_stagedOrder, stage.DirectoryToSyncs_referenceOrder, directorytosync, "DirectoryToSync")
}

func (directorytoupload *DirectoryToUpload) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.DirectoryToUpload_stagedOrder, stage.DirectoryToUploads_referenceOrder, directorytoupload, "DirectoryToUpload")
}

func (filetodownload *FileToDownload) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.FileToDownload_stagedOrder, stage.FileToDownloads_referenceOrder, filetodownload, "FileToDownload")
}

func (filetoupload *FileToUpload) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.FileToUpload_stagedOrder, stage.FileToUploads_referenceOrder, filetoupload, "FileToUpload")
}

func (message *Message) GongGetOrder(stage *Stage) uint {
	return __gong__getOrder(stage.Message_stagedOrder, stage.Messages_referenceOrder, message, "Message")
}

// GongGetIdentifier returns a unique identifier of the instance in the staging area
// This identifier is composed of the Gongstruct name and the order of the instance
// in the staging area
// It is used to identify instances across sessions
// insertion point per named struct
func (directorytosync *DirectoryToSync) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(directorytosync, directorytosync.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (directorytosync *DirectoryToSync) GongGetReferenceIdentifier(stage *Stage) string {
	return directorytosync.GongGetIdentifier(stage)
}

func (directorytoupload *DirectoryToUpload) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(directorytoupload, directorytoupload.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (directorytoupload *DirectoryToUpload) GongGetReferenceIdentifier(stage *Stage) string {
	return directorytoupload.GongGetIdentifier(stage)
}

func (filetodownload *FileToDownload) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(filetodownload, filetodownload.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (filetodownload *FileToDownload) GongGetReferenceIdentifier(stage *Stage) string {
	return filetodownload.GongGetIdentifier(stage)
}

func (filetoupload *FileToUpload) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(filetoupload, filetoupload.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (filetoupload *FileToUpload) GongGetReferenceIdentifier(stage *Stage) string {
	return filetoupload.GongGetIdentifier(stage)
}

func (message *Message) GongGetIdentifier(stage *Stage) string {
	return __gong__formatIdentifier(message, message.GongGetOrder(stage))
}

// GongGetReferenceIdentifier returns an identifier when it was staged (it may have been unstaged since)
func (message *Message) GongGetReferenceIdentifier(stage *Stage) string {
	return message.GongGetIdentifier(stage)
}

// MarshallIdentifier returns the code to instantiate the instance
// in a marshalling file
// insertion point per named struct
func (directorytosync *DirectoryToSync) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(directorytosync.GongGetIdentifier(stage), "DirectoryToSync", directorytosync.Name)
}

func (directorytoupload *DirectoryToUpload) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(directorytoupload.GongGetIdentifier(stage), "DirectoryToUpload", directorytoupload.Name)
}

func (filetodownload *FileToDownload) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(filetodownload.GongGetIdentifier(stage), "FileToDownload", filetodownload.Name)
}

func (filetoupload *FileToUpload) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(filetoupload.GongGetIdentifier(stage), "FileToUpload", filetoupload.Name)
}

func (message *Message) GongMarshallIdentifier(stage *Stage) string {
	return __gong__marshallIdentifier(message.GongGetIdentifier(stage), "Message", message.Name)
}

// insertion point for unstaging
func (directorytosync *DirectoryToSync) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(directorytosync.GongGetReferenceIdentifier(stage))
}

func (directorytoupload *DirectoryToUpload) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(directorytoupload.GongGetReferenceIdentifier(stage))
}

func (filetodownload *FileToDownload) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(filetodownload.GongGetReferenceIdentifier(stage))
}

func (filetoupload *FileToUpload) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(filetoupload.GongGetReferenceIdentifier(stage))
}

func (message *Message) GongMarshallUnstaging(stage *Stage) string {
	return __gong__marshallUnstaging(message.GongGetReferenceIdentifier(stage))
}

func GongIntToLetters(number int32) (letters string) {
	number--
	if firstLetter := number / 26; firstLetter > 0 {
		letters += GongIntToLetters(firstLetter)
		letters += string('A' + number%26)
	} else {
		letters += string('A' + number)
	}

	return
}

// GongGenerateReproducibleUUIDv4 creates a deterministic UUIDv4 based on a string and a positive integer.
func GongGenerateReproducibleUUIDv4(seedStr string, seedInt uint64) string {
	// 1. Create a deterministic hash from the inputs using SHA-256
	h := sha256.New()

	// Write the string to the hash
	h.Write([]byte(seedStr))

	// Write the integer to the hash (using BigEndian to ensure consistency across architectures)
	intBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(intBytes, seedInt)
	h.Write(intBytes)

	// 2. Extract the first 16 bytes from our resulting hash
	hashBytes := h.Sum(nil)
	uuid := make([]byte, 16)
	copy(uuid, hashBytes[:16])

	// 3. Set the Version to 4 (0100 in binary)
	// We take the 7th byte, clear the top 4 bits with & 0x0f, and set the top bits to 0100 with | 0x40
	uuid[6] = (uuid[6] & 0x0f) | 0x40

	// 4. Set the Variant to RFC4122 (10 in binary)
	// We take the 9th byte, clear the top 2 bits with & 0x3f, and set the top bits to 10 with | 0x80
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	// 5. Format and return the byte array as a standard UUID string
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

func __gong__appendInstances[T interface {
	comparable
	GongstructIF
}](res []GongstructIF, m map[T]struct{}) []GongstructIF {
	for instance := range m {
		res = append(res, instance)
	}
	return res
}

func __gong__getUUID(stage *Stage, instance GongstructIF) string {
	if __gong__, ok := any(instance).(interface{ GongGetUUIDCustom(stage *Stage) string }); ok {
		return __gong__.GongGetUUIDCustom(stage)
	}
	return GongGenerateReproducibleUUIDv4(GongGetGongstructNameFromPointer(instance), uint64(stage.GetOrder(instance)))
}

func __gong__computeReferencePass1[T interface {
	comparable
	GongstructIF
}](
	stage *Stage,
	staged map[T]struct{},
	ref *map[T]T,
	refOrder *map[T]uint,
	inst *map[T]T,
) {
	*ref = make(map[T]T, len(staged))
	*refOrder = make(map[T]uint, len(staged))
	*inst = make(map[T]T, len(staged))
	for instance := range staged {
		_copy := instance.GongCopy().(T)
		(*ref)[instance] = _copy
		(*inst)[_copy] = instance
		(*refOrder)[_copy] = instance.GongGetOrder(stage)
	}
}

func __gong__computeReferencePass2[T interface {
	comparable
	GongstructIF
	GongReconstructPointersFromReferences(*Stage, T)
}](staged map[T]struct{}, reference map[T]T, stage *Stage) {
	for instance := range staged {
		reference[instance].GongReconstructPointersFromReferences(stage, instance)
	}
}

func __gong__getOrder[T comparable](stagedOrder, refOrder map[T]uint, instance T, typeName string) uint {
	if order, ok := stagedOrder[instance]; ok {
		return order
	}
	if order, ok := refOrder[instance]; ok {
		return order
	}
	log.Printf("instance %p of type %s was not staged and does not have a reference order", any(instance), typeName)
	return 0
}

func __gong__formatIdentifier(s GongstructIF, order uint) string {
	return fmt.Sprintf("__models__%s__%08d_", s.GongGetGongstructName(), order)
}

func __gong__marshallIdentifier(identifier, structName, name string) string {
	decl := strings.ReplaceAll(GongIdentifiersDecls, "{{Identifier}}", identifier)
	decl = strings.ReplaceAll(decl, "{{GeneratedStructName}}", structName)
	return strings.ReplaceAll(decl, "{{GeneratedFieldNameValue}}", __gong__toRawStringLiteral(name))
}

func __gong__marshallUnstaging(identifier string) string {
	return strings.ReplaceAll(GongUnstageStmt, "{{Identifier}}", identifier)
}

// end of template
