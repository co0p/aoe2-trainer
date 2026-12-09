//go:build darwin && cgo

// Package screencapture captures the Age of Empires II window using macOS
// ScreenCaptureKit.
package screencapture

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework ScreenCaptureKit -framework ImageIO -framework CoreGraphics -framework Foundation

#import <AppKit/AppKit.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#import <ImageIO/ImageIO.h>
#include <stdlib.h>
#include <string.h>

static SCWindow *gWindow = nil;
static int gOnScreen = 0;
static double gX = 0;
static double gY = 0;
static double gWidth = 0;
static double gHeight = 0;

static int findGameWindow(void) {
    [NSApplication sharedApplication];
    gWindow = nil;
    __block int found = 0;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);
    [SCShareableContent getShareableContentExcludingDesktopWindows:NO onScreenWindowsOnly:NO completionHandler:^(SCShareableContent *content, NSError *error) {
        if (content != nil) {
            CGFloat best = 0;
            for (SCWindow *w in content.windows) {
                NSString *app = w.owningApplication.applicationName ?: @"";
                if (![app containsString:@"Age of Empires"]) continue;
                CGFloat area = w.frame.size.width * w.frame.size.height;
                if (area > best) {
                    best = area;
                    gWindow = w;
                    found = 1;
                }
            }
            if (gWindow != nil) {
                gOnScreen = gWindow.isOnScreen ? 1 : 0;
                gX = gWindow.frame.origin.x;
                gY = gWindow.frame.origin.y;
                gWidth = gWindow.frame.size.width;
                gHeight = gWindow.frame.size.height;
            }
        }
        dispatch_semaphore_signal(sem);
    }];
    dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 5 * NSEC_PER_SEC));
    return found;
}

static uint32_t gameWindowID(void) {
    return gWindow != nil ? (uint32_t)gWindow.windowID : 0;
}

static double gameWindowX(void) {
    return gX;
}

static double gameWindowY(void) {
    return gY;
}

static double gameWindowWidth(void) {
    return gWidth;
}

static double gameWindowHeight(void) {
    return gHeight;
}

static int gameWindowOnScreen(void) {
    return gOnScreen;
}

static int captureWindow(void **out, size_t *outLen, char **err) {
    if (gWindow == nil) {
        *err = strdup("game window not found");
        return 1;
    }
    if (!gOnScreen) {
        *err = strdup("game window is not visible");
        return 2;
    }

    SCContentFilter *filter = [[SCContentFilter alloc] initWithDesktopIndependentWindow:gWindow];
    SCStreamConfiguration *config = [[SCStreamConfiguration alloc] init];
    config.width = (size_t)(gWidth * 2);
    config.height = (size_t)(gHeight * 2);
    config.showsCursor = NO;

    __block NSData *png = nil;
    __block char *message = NULL;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);
    [SCScreenshotManager captureImageWithFilter:filter configuration:config completionHandler:^(CGImageRef image, NSError *error) {
        if (image != nil) {
            NSMutableData *data = [NSMutableData data];
            CGImageDestinationRef dest = CGImageDestinationCreateWithData((__bridge CFMutableDataRef)data, CFSTR("public.png"), 1, NULL);
            if (dest != NULL) {
                CGImageDestinationAddImage(dest, image, NULL);
                if (CGImageDestinationFinalize(dest)) {
                    png = data;
                }
                CFRelease(dest);
            }
        } else if (error != nil) {
            message = strdup([[error description] UTF8String]);
        }
        dispatch_semaphore_signal(sem);
    }];
    dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, 10 * NSEC_PER_SEC));

    if (png == nil) {
        *err = message != NULL ? message : strdup("capture failed");
        return 3;
    }

    *outLen = png.length;
    *out = malloc(png.length);
    memcpy(*out, png.bytes, png.length);
    return 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

var (
	// ErrGameNotRunning means no Age of Empires II window exists.
	ErrGameNotRunning = errors.New("age of empires is not running")
	// ErrGameNotVisible means the game window is on another Space.
	ErrGameNotVisible = errors.New("age of empires window is not visible")
)

var captureMu sync.Mutex

// Window describes the game window in points, using the top-left screen origin
// used by ScreenCaptureKit.
type Window struct {
	ID       uint32
	X        float64
	Y        float64
	Width    float64
	Height   float64
	OnScreen bool
}

// FindGame returns the largest Age of Empires II window.
func FindGame() (Window, error) {
	captureMu.Lock()
	defer captureMu.Unlock()

	return findGame()
}

// CaptureGame finds the game window and returns a PNG of it. Captures are
// serialised because the underlying window lookup is shared.
func CaptureGame() ([]byte, error) {
	captureMu.Lock()
	defer captureMu.Unlock()

	window, err := findGame()
	if err != nil {
		return nil, err
	}
	return window.Capture()
}

func findGame() (Window, error) {
	if C.findGameWindow() == 0 {
		return Window{}, ErrGameNotRunning
	}
	return Window{
		ID:       uint32(C.gameWindowID()),
		X:        float64(C.gameWindowX()),
		Y:        float64(C.gameWindowY()),
		Width:    float64(C.gameWindowWidth()),
		Height:   float64(C.gameWindowHeight()),
		OnScreen: C.gameWindowOnScreen() == 1,
	}, nil
}

// Capture returns a PNG of the whole game window.
func (w Window) Capture() ([]byte, error) {
	if !w.OnScreen {
		return nil, ErrGameNotVisible
	}

	var data unsafe.Pointer
	var length C.size_t
	var message *C.char
	if rc := C.captureWindow(&data, &length, &message); rc != 0 {
		if message != nil {
			defer C.free(unsafe.Pointer(message))
			return nil, fmt.Errorf("capture game window: %s", C.GoString(message))
		}
		return nil, fmt.Errorf("capture game window: code %d", int(rc))
	}
	defer C.free(data)

	return C.GoBytes(data, C.int(length)), nil
}
