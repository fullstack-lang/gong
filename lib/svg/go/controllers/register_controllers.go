// generated code - do not edit
package controllers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/fullstack-lang/gong/lib/svg/go/orm"

	"github.com/gorilla/websocket"
)

// genQuery return the name of the column
func genQuery(columnName string) string {
	return fmt.Sprintf("%s = ?", columnName)
}

var _ = genQuery

// A GenericError is the default error message that is generated.
// For certain status codes there are more appropriate error structures.
//
// swagger:response genericError
type GenericError struct {
	// in: body
	Body struct {
		Code    int32  `json:"code"`
		Message string `json:"message"`
	} `json:"body"`
}

// A ValidationError is an that is generated for validation failures.
// It has the same fields as a generic error but adds a Field property.
//
// swagger:response validationError
type ValidationError struct {
	// in: body
	Body struct {
		Code    int32  `json:"code"`
		Message string `json:"message"`
		Field   string `json:"field"`
	} `json:"body"`
}

// registerControllers register controllers
func registerControllers(mux *http.ServeMux) {
	base := "/api/github.com/fullstack-lang/gong/lib/svg/go/v1"

	mux.HandleFunc("PATCH " + base + "/animates/{id}", GetController().UpdateAnimate)
	mux.HandleFunc("PUT " + base + "/animates/{id}", GetController().UpdateAnimate)

	mux.HandleFunc("PATCH " + base + "/circles/{id}", GetController().UpdateCircle)
	mux.HandleFunc("PUT " + base + "/circles/{id}", GetController().UpdateCircle)

	mux.HandleFunc("PATCH " + base + "/conditions/{id}", GetController().UpdateCondition)
	mux.HandleFunc("PUT " + base + "/conditions/{id}", GetController().UpdateCondition)

	mux.HandleFunc("PATCH " + base + "/controlpoints/{id}", GetController().UpdateControlPoint)
	mux.HandleFunc("PUT " + base + "/controlpoints/{id}", GetController().UpdateControlPoint)

	mux.HandleFunc("PATCH " + base + "/ellipses/{id}", GetController().UpdateEllipse)
	mux.HandleFunc("PUT " + base + "/ellipses/{id}", GetController().UpdateEllipse)

	mux.HandleFunc("PATCH " + base + "/filetodownloads/{id}", GetController().UpdateFileToDownload)
	mux.HandleFunc("PUT " + base + "/filetodownloads/{id}", GetController().UpdateFileToDownload)

	mux.HandleFunc("PATCH " + base + "/layers/{id}", GetController().UpdateLayer)
	mux.HandleFunc("PUT " + base + "/layers/{id}", GetController().UpdateLayer)

	mux.HandleFunc("PATCH " + base + "/lines/{id}", GetController().UpdateLine)
	mux.HandleFunc("PUT " + base + "/lines/{id}", GetController().UpdateLine)

	mux.HandleFunc("PATCH " + base + "/links/{id}", GetController().UpdateLink)
	mux.HandleFunc("PUT " + base + "/links/{id}", GetController().UpdateLink)

	mux.HandleFunc("PATCH " + base + "/linkanchoredpaths/{id}", GetController().UpdateLinkAnchoredPath)
	mux.HandleFunc("PUT " + base + "/linkanchoredpaths/{id}", GetController().UpdateLinkAnchoredPath)

	mux.HandleFunc("PATCH " + base + "/linkanchoredtexts/{id}", GetController().UpdateLinkAnchoredText)
	mux.HandleFunc("PUT " + base + "/linkanchoredtexts/{id}", GetController().UpdateLinkAnchoredText)

	mux.HandleFunc("PATCH " + base + "/menuitems/{id}", GetController().UpdateMenuItem)
	mux.HandleFunc("PUT " + base + "/menuitems/{id}", GetController().UpdateMenuItem)

	mux.HandleFunc("PATCH " + base + "/paths/{id}", GetController().UpdatePath)
	mux.HandleFunc("PUT " + base + "/paths/{id}", GetController().UpdatePath)

	mux.HandleFunc("PATCH " + base + "/points/{id}", GetController().UpdatePoint)
	mux.HandleFunc("PUT " + base + "/points/{id}", GetController().UpdatePoint)

	mux.HandleFunc("PATCH " + base + "/polygones/{id}", GetController().UpdatePolygone)
	mux.HandleFunc("PUT " + base + "/polygones/{id}", GetController().UpdatePolygone)

	mux.HandleFunc("PATCH " + base + "/polylines/{id}", GetController().UpdatePolyline)
	mux.HandleFunc("PUT " + base + "/polylines/{id}", GetController().UpdatePolyline)

	mux.HandleFunc("PATCH " + base + "/rects/{id}", GetController().UpdateRect)
	mux.HandleFunc("PUT " + base + "/rects/{id}", GetController().UpdateRect)

	mux.HandleFunc("PATCH " + base + "/rectanchoredpaths/{id}", GetController().UpdateRectAnchoredPath)
	mux.HandleFunc("PUT " + base + "/rectanchoredpaths/{id}", GetController().UpdateRectAnchoredPath)

	mux.HandleFunc("PATCH " + base + "/rectanchoredpngimages/{id}", GetController().UpdateRectAnchoredPngImage)
	mux.HandleFunc("PUT " + base + "/rectanchoredpngimages/{id}", GetController().UpdateRectAnchoredPngImage)

	mux.HandleFunc("PATCH " + base + "/rectanchoredrects/{id}", GetController().UpdateRectAnchoredRect)
	mux.HandleFunc("PUT " + base + "/rectanchoredrects/{id}", GetController().UpdateRectAnchoredRect)

	mux.HandleFunc("PATCH " + base + "/rectanchoredtexts/{id}", GetController().UpdateRectAnchoredText)
	mux.HandleFunc("PUT " + base + "/rectanchoredtexts/{id}", GetController().UpdateRectAnchoredText)

	mux.HandleFunc("PATCH " + base + "/rectlinklinks/{id}", GetController().UpdateRectLinkLink)
	mux.HandleFunc("PUT " + base + "/rectlinklinks/{id}", GetController().UpdateRectLinkLink)

	mux.HandleFunc("PATCH " + base + "/svgs/{id}", GetController().UpdateSVG)
	mux.HandleFunc("PUT " + base + "/svgs/{id}", GetController().UpdateSVG)

	mux.HandleFunc("PATCH " + base + "/svgtexts/{id}", GetController().UpdateSvgText)
	mux.HandleFunc("PUT " + base + "/svgtexts/{id}", GetController().UpdateSvgText)

	mux.HandleFunc("PATCH " + base + "/texts/{id}", GetController().UpdateText)
	mux.HandleFunc("PUT " + base + "/texts/{id}", GetController().UpdateText)

	mux.HandleFunc("GET " + base + "/commitfrombacknb", GetController().GetLastCommitFromBackNb)
	mux.HandleFunc("GET " + base + "/pushfromfrontnb", GetController().GetLastPushFromFrontNb)
	mux.HandleFunc("GET " + base + "/ws/stage", GetController().onWebSocketRequestForBackRepoContent)
	mux.HandleFunc("GET " + base + "/stacks", GetController().stacks)
}

func (controller *Controller) stacks(w http.ResponseWriter, r *http.Request) {

	var res []string

	for k := range controller.Map_BackRepos {
		res = append(res, k)
	}

	writeJSON(w, http.StatusOK, res)
}

// onWebSocketRequestForBackRepoContent is a function that is started each time
// a web socket request is received
//
// 1. upgrade the incomming web connection to a web socket
// 1. it subscribe to the backend commit number broadcaster
// 1. it stays live and pool for incomming backend commit number broadcast and forward
// them on the web socket connection
func (controller *Controller) onWebSocketRequestForBackRepoContent(w http.ResponseWriter, r *http.Request) {

	// log.Println("Stack github.com/fullstack-lang/gong/lib/svg/go, onWebSocketRequestForBackRepoContent")

	// Upgrader specifies parameters for upgrading an HTTP connection to a
	// WebSocket connection.

	var upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				// log.Printf("CheckOrigin: Origin header is empty. Request from: %s", r.RemoteAddr)
			} else {
				// log.Printf("CheckOrigin: Accepted connection from Origin '%s'", origin)
			}

			// Always return true to allow connections from Cloud Run and other environments
			// that do not send explicit ports in their Origin headers.
			return true
		},
	}

	wsConnection, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer wsConnection.Close()

	// Create a context that is canceled when the connection is closed
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	values := r.URL.Query()
	stackPath := ""
	if len(values) == 1 {
		value := values["Name"]
		if len(value) == 1 {
			stackPath = value[0]
			// log.Println("GetLastCommitFromBackNb", "Name", stackPath)
		}
	}

	index := controller.listenerIndex
	controller.listenerIndex++

	backRepo := controller.Map_BackRepos[stackPath]
	if backRepo == nil {
		message := "WebSocket Connect, Stack github.com/fullstack-lang/gong/lib/svg/go, Unkown stack: \"" + stackPath + "\"\n"

		message += "Availabe stack names are:\n"
		for k := range controller.Map_BackRepos {
			message += k + "\n"
		}

		log.Panic(message)
	}
	updateCommitBackRepoNbChannel := backRepo.SubscribeToCommitNb(ctx)

	// Start a goroutine to read from the WebSocket to detect disconnection
	go func() {
		for {
			// ReadMessage is used to detect client disconnection
			_, _, err := wsConnection.ReadMessage()
			if err != nil {
				log.Println("github.com/fullstack-lang/gong/lib/svg/go", stackPath, "WS client disconnected:", err)
				cancel() // Cancel the context
				return
			}
		}
	}()

	backRepoData := new(orm.BackRepoData)
	orm.CopyBackRepoToBackRepoData(backRepo, backRepoData)
	backRepoData.GONG__Index = index

	refresh := 0
	// Marshal the data to JSON first to be able to get its size
	jsonData, err := json.Marshal(backRepoData)
	if err != nil {
		log.Printf("Error marshaling JSON: %v", err)
		return
	}

	// Get the size of the JSON data in bytes
	jsonSize := len(jsonData)

	// Calculate the full SHA-256 hash
	fullHash := sha256.Sum256(jsonData)

	// Use the first 12 characters for a shorter, yet highly unique, signature
	shortHash := hex.EncodeToString(fullHash[:])[0:12]
	_ = shortHash

	// Use WriteMessage to send the pre-marshaled JSON data.
	// websocket.TextMessage is typically what WriteJSON uses.
	err = wsConnection.WriteMessage(websocket.TextMessage, jsonData)
	if err != nil {
		log.Println("github.com/fullstack-lang/gong/lib/svg/go:\n",
			"client no longer receiver web socket message, assuming it is no longer alive, closing websocket handler")
		fmt.Println(err)
		return
	} else {
		// 1. Extract the component name from the long path for cleaner logs
		// For example, "github.com/fullstack-lang/gong/lib/table/go" becomes "table"
		parts := strings.Split("github.com/fullstack-lang/gong/lib/svg/go", "/") // Assuming goFilePath holds the path
		component := "unknown"
		if len(parts) > 2 {
			component = parts[len(parts)-2]
		}

		displayStackPath := stackPath
		if len(displayStackPath) > 85 {
			displayStackPath = displayStackPath[:82] + "..."
		}

		// 2. Use a single, formatted log line
		log.Printf(
			"%-12s | %-85s | Idx: %d | Size: %-9s",
			component,
			displayStackPath,
			index,
			formatBytes(jsonSize),
		)
	}
	for {
		select {
		case <-ctx.Done():
			// Context canceled, exit the loop
			return
		default:
			for nbCommitBackRepo := range updateCommitBackRepoNbChannel {
				_ = nbCommitBackRepo
				refresh += 1

				backRepoData := new(orm.BackRepoData)
				orm.CopyBackRepoToBackRepoData(backRepo, backRepoData)
				backRepoData.GONG__Index = index

				// Set write deadline to prevent blocking indefinitely
				wsConnection.SetWriteDeadline(time.Now().Add(10 * time.Second))

				// Send backRepo data
				// Marshal the data to JSON first to be able to get its size
				jsonData, err := json.Marshal(backRepoData)
				if err != nil {
					log.Printf("Error marshaling JSON: %v", err)
					return
				}

				// Get the size of the JSON data in bytes
				jsonSize := len(jsonData)

				// Calculate the full SHA-256 hash
				fullHash := sha256.Sum256(jsonData)

				// Use the first 12 characters for a shorter, yet highly unique, signature
				shortHash := hex.EncodeToString(fullHash[:])[0:12]
				_ = shortHash

				// Use WriteMessage to send the pre-marshaled JSON data.
				// websocket.TextMessage is typically what WriteJSON uses.
				err = wsConnection.WriteMessage(websocket.TextMessage, jsonData)
				if err != nil {
					log.Println("github.com/fullstack-lang/gong/lib/svg/go:\n",
						"client no longer receiver web socket message, assuming it is no longer alive, closing websocket handler")
					fmt.Println(err)
					return
				} else {
					// 1. Extract the component name from the long path for cleaner logs
					// For example, "github.com/fullstack-lang/gong/lib/table/go" becomes "table"
					parts := strings.Split("github.com/fullstack-lang/gong/lib/svg/go", "/") // Assuming goFilePath holds the path
					component := "unknown"
					if len(parts) > 2 {
						component = parts[len(parts)-2]
					}

					displayStackPath := stackPath
					if len(displayStackPath) > 85 {
						displayStackPath = displayStackPath[:82] + "..."
					}

					// 2. Use a single, formatted log line
					log.Printf(
						"%-12s | %-85s | Idx: %d | Size: %-9s",
						component,
						displayStackPath,
						index,
						formatBytes(jsonSize),
					)
				}
			}
		}
	}
}

// formatBytes converts a size in bytes to a human-readable string (KB, MB, GB).
func formatBytes(size int) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	sizeInKB := float64(size) / 1024.0
	if sizeInKB < 1024.0 {
		// For KB, show one decimal place if it's not a whole number
		if math.Mod(sizeInKB, 1.0) == 0 {
			return fmt.Sprintf("%.0f KB", sizeInKB)
		}
		return fmt.Sprintf("%.1f KB", sizeInKB)
	}
	sizeInMB := sizeInKB / 1024.0
	return fmt.Sprintf("%.2f MB", sizeInMB)
}

// swagger:route GET /commitfrombacknb backrepo GetLastCommitFromBackNb
func (controller *Controller) GetLastCommitFromBackNb(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()
	stackPath := ""
	if len(values) == 1 {
		value := values["Name"]
		if len(value) == 1 {
			stackPath = value[0]
			// log.Println("GetLastCommitFromBackNb", "Name", stackPath)
		}
	}
	backRepo := controller.Map_BackRepos[stackPath]
	if backRepo == nil {
		message := "Stack github.com/fullstack-lang/gong/lib/svg/go, Unkown stack: \"" + stackPath + "\"\n"

		message += "Availabe stack names are:\n"
		for k := range controller.Map_BackRepos {
			message += k + "\n"
		}

		log.Panic(message)
	}
	res := backRepo.GetLastCommitFromBackNb()

	writeJSON(w, http.StatusOK, res)
}

// swagger:route GET /pushfromfrontnb backrepo GetLastPushFromFrontNb
func (controller *Controller) GetLastPushFromFrontNb(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()
	stackPath := ""
	if len(values) == 1 {
		value := values["Name"]
		if len(value) == 1 {
			stackPath = value[0]
			// log.Println("GetLastPushFromFrontNb", "Name", stackPath)
		}
	}
	backRepo := controller.Map_BackRepos[stackPath]
	if backRepo == nil {
		message := "GET Stack github.com/fullstack-lang/gong/lib/svg/go, Unkown stack: \"" + stackPath + "\"\n"

		message += "Availabe stack names are:\n"
		for k := range controller.Map_BackRepos {
			message += k + "\n"
		}

		log.Panic(message)
	}
	res := backRepo.GetLastPushFromFrontNb()

	writeJSON(w, http.StatusOK, res)
}
