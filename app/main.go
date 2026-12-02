package main

import (
	"embed"
	"log"
	"os"
	"syscall"
	"unsafe"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/factory"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// SECTION: Embedded frontend assets
// Embed the frontend build output into the application binary.
//
//go:embed all:frontend/dist
var assets embed.FS

// SECTION: Application entry point
func main() {
	// STEP: Initialize application context
	appContext, err := appbase.NewAppContext()
	if err != nil {
		showStartupError(err.Error())
		os.Exit(1)
	}

	// STEP: Initialize dependencies
	configure := factory.CreateConfigureBinding(appContext)

	// STEP: Initialize application
	app := application.New(application.Options{
		Name:        "ARIADNE",
		Description: "Design Authoring Tool",
		Services: []application.Service{
			application.NewService(configure),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	// STEP: Configure main window
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "ARIADNE",
		Width:            1000,
		Height:           618,
		MinWidth:         960,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(255, 255, 255),
		URL:              "/",
	})

	// STEP: Run application
	err = app.Run()
	if err != nil {
		log.Fatal(err)
	}
}

// SECTION: Package Functions

// FUNCTION: private Function
// NOTE: Use a native Windows dialog because Wails has not been initialized yet.
func showStartupError(message string) {
	titlePtr, err := syscall.UTF16PtrFromString("ARIADNE")
	if err != nil {
		log.Print(err)
		return
	}

	messagePtr, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		log.Print(err)
		return
	}

	messageBox := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	messageBox.Call(
		0,
		uintptr(unsafe.Pointer(messagePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		0x10,
	)
}
