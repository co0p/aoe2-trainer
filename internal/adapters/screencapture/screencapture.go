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

*/
import "C"

import (
	"errors"
	"sync"
)

var (
	// ErrGameNotRunning means no Age of Empires II window exists.
	ErrGameNotRunning = errors.New("age of empires is not running")
)

var captureMu sync.Mutex

// Window describes the game window in points, using the top-left screen origin
// used by ScreenCaptureKit.
type Window struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// FindGame returns the largest Age of Empires II window.
func FindGame() (Window, error) {
	captureMu.Lock()
	defer captureMu.Unlock()

	return findGame()
}

func findGame() (Window, error) {
	if C.findGameWindow() == 0 {
		return Window{}, ErrGameNotRunning
	}
	return Window{
		X:      float64(C.gameWindowX()),
		Y:      float64(C.gameWindowY()),
		Width:  float64(C.gameWindowWidth()),
		Height: float64(C.gameWindowHeight()),
	}, nil
}
