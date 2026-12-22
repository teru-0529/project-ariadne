package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"strconv"
	"syscall"
	"unsafe"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/factory"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"golang.org/x/sys/windows"
)

// SECTION: Embedded frontend assets
// Embed the frontend build output into the application binary.
//
//go:embed all:frontend/dist
var assets embed.FS

// SECTION: Application entry point

func main() {
	pid, err := parseRestartPID(os.Args[1:])
	if err != nil {
		showStartupError(err.Error())
		os.Exit(1)
	}

	if pid != 0 {
		if err := waitForPreviousProcess(pid); err != nil {
			showStartupError(err.Error())
			os.Exit(1)
		}
	}

	os.Exit(run())
}

// FUNCTION: private Function
func run() int {
	// STEP: Initialize application context
	appContext, err := appbase.NewAppContext()
	if err != nil {
		showStartupError(err.Error())
		return 1
	}

	// STEP: Initialize logging
	appbase.InitializeLogging(appContext)

	// STEP: Initialize dependencies
	configure := factory.CreateConfigureBinding(appContext)
	serviceManagement := factory.CreateServiceManagementBinding(appContext)
	manual := factory.CreateManualBinding(appContext)

	// STEP: Initialize application
	app := application.New(application.Options{
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.project-ariadne.ariadne",
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
				appbase.Warn(appContext, "Another application instance launch was detected.")
			},
		},
		Name:        "ARIADNE",
		Description: "Design Authoring Tool",
		Services: []application.Service{
			application.NewService(configure),
			application.NewService(serviceManagement),
			application.NewService(manual),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	// STEP: Log application lifecycle
	appbase.Info(appContext, "Application started.")
	defer appbase.Info(appContext, "Application stopped.")

	// STEP: Configure main window
	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "ARIADNE",
		Width:            1000,
		Height:           618,
		MinWidth:         960,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(255, 255, 255),
		URL:              "/",
	})

	mainWindow.OnWindowEvent(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		if window, exists := app.Window.GetByName("manual"); exists {
			window.Close()
		}
	})

	// STEP: Run application
	err = app.Run()
	if err != nil {
		appbase.Error(appContext, err)
		return 1
	}
	return 0
}

// SECTION: Package Functions

// FUNCTION: private Function
func parseRestartPID(args []string) (uint32, error) {
	if len(args) == 0 {
		return 0, nil
	}

	if len(args) != 2 || args[0] != "--restart-from" {
		return 0, fmt.Errorf("invalid startup arguments")
	}

	pid, err := strconv.ParseUint(args[1], 10, 32)
	if err != nil || pid == 0 {
		return 0, fmt.Errorf("invalid restart process ID: %s", args[1])
	}

	return uint32(pid), nil
}

// FUNCTION: private Function
func waitForPreviousProcess(pid uint32) error {
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		if err == windows.ERROR_INVALID_PARAMETER {
			return nil
		}
		return fmt.Errorf("failed to open previous process: %w", err)
	}
	defer windows.CloseHandle(handle)

	result, err := windows.WaitForSingleObject(handle, windows.INFINITE)
	if err != nil {
		return fmt.Errorf("failed to wait for previous process: %w", err)
	}
	if result != windows.WAIT_OBJECT_0 {
		return fmt.Errorf("unexpected process wait result: %d", result)
	}

	return nil
}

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
