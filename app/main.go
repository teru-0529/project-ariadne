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

// TODO: Separate the application lifecycle into run() int and return its exit code through os.Exit in main().
func main() {
	// STEP: Initialize application context
	appContext, err := appbase.NewAppContext()
	if err != nil {
		showStartupError(err.Error())
		// TODO: Return exit code 1 from run().
		os.Exit(1)
	}

	// STEP: Initialize logging
	appbase.InitializeLogging(appContext)

	// STEP: Initialize dependencies
	configure := factory.CreateConfigureBinding(appContext)

	// STEP: Initialize application
	app := application.New(application.Options{
		// TODO: Configure Single Instance and log a warning on second instance launch.
		Name:        "ARIADNE",
		Description: "Design Authoring Tool",
		Services: []application.Service{
			application.NewService(configure),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	// TODO: Log application startup and defer shutdown logging.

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
		// TODO: Log the error and return exit code 1 instead of calling log.Fatal.
		log.Fatal(err)
	}
	// TODO: Return exit code 0 on successful completion.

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
