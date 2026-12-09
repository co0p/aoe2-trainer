//go:build darwin && cgo

// Package overlay displays the trainer image above the game.
package overlay

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework QuartzCore -framework Foundation

#import <AppKit/AppKit.h>
#import <QuartzCore/QuartzCore.h>
#import <dispatch/dispatch.h>
#include <stdlib.h>

static NSWindow *gWindow = nil;
static NSImageView *gImageView = nil;

static void ensureApp(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
        [NSApp finishLaunching];
    });
}

static int createOverlay(const void *bytes, size_t length, double x, double y, double width, double height) {
    @autoreleasepool {
        ensureApp();

        NSData *data = [NSData dataWithBytes:bytes length:length];
        NSImage *image = [[NSImage alloc] initWithData:data];
        if (image == nil) {
            return 1;
        }

        gWindow = [[NSWindow alloc] initWithContentRect:NSMakeRect(x, y, width, height)
                                              styleMask:NSWindowStyleMaskBorderless
                                                backing:NSBackingStoreBuffered
                                                  defer:NO];
        [gWindow setOpaque:NO];
        [gWindow setBackgroundColor:[NSColor clearColor]];
        [gWindow setLevel:NSStatusWindowLevel];
        [gWindow setIgnoresMouseEvents:YES];
        [gWindow setHasShadow:NO];
        [gWindow setHidesOnDeactivate:NO];
        [gWindow setReleasedWhenClosed:NO];
        [gWindow setCollectionBehavior:(NSWindowCollectionBehaviorCanJoinAllSpaces |
                                        NSWindowCollectionBehaviorFullScreenAuxiliary |
                                        NSWindowCollectionBehaviorStationary)];

        gImageView = [[NSImageView alloc] initWithFrame:NSMakeRect(0, 0, width, height)];
        [gImageView setImage:image];
        [gImageView setImageScaling:NSImageScaleAxesIndependently];
        [gImageView setWantsLayer:YES];
        [gImageView layer].cornerRadius = 6.0;
        [gImageView layer].masksToBounds = YES;

        [gWindow setContentView:gImageView];
        [gWindow orderFrontRegardless];
        return 0;
    }
}

static int showHintOverlay(const void *bytes, size_t length, double x, double y, double width, double height) {
    return createOverlay(bytes, length, x, y, width, height);
}

static int updateOverlay(const void *bytes, size_t length) {
    @autoreleasepool {
        NSData *data = [NSData dataWithBytes:bytes length:length];
        dispatch_async(dispatch_get_main_queue(), ^{
            NSImage *image = [[NSImage alloc] initWithData:data];
            if (image != nil && gImageView != nil) {
                [gImageView setImage:image];
            }
        });
        return 0;
    }
}

static double mainScreenHeight(void) {
    ensureApp();
    return [NSScreen mainScreen].frame.size.height;
}

static void runOverlay(void) {
    [NSApp run];
}

static void stopOverlay(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        [gWindow orderOut:nil];
        [NSApp stop:nil];
        NSEvent *event = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
                                            location:NSZeroPoint
                                       modifierFlags:0
                                           timestamp:0
                                        windowNumber:0
                                             context:nil
                                             subtype:0
                                               data1:0
                                               data2:0];
        [NSApp postEvent:event atStart:YES];
    });
}
*/
import "C"

import (
	"context"
	"fmt"
	"runtime"
	"unsafe"
)

// MainScreenHeight returns the main screen height in points.
func MainScreenHeight() float64 {
	return float64(C.mainScreenHeight())
}

// HintOverlay is a borderless window that displays the hint strip.
type HintOverlay struct{}

// NewHint creates the hint window with its first image. It must be called from
// the main thread.
func NewHint(frame Frame, image []byte) (*HintOverlay, error) {
	if len(image) == 0 {
		return nil, fmt.Errorf("hint image is empty")
	}

	rc := C.showHintOverlay(
		unsafe.Pointer(&image[0]),
		C.size_t(len(image)),
		C.double(frame.X),
		C.double(frame.Y),
		C.double(frame.Width),
		C.double(frame.Height),
	)
	if rc != 0 {
		return nil, fmt.Errorf("create hint overlay")
	}
	return &HintOverlay{}, nil
}

// SetImage replaces the hint image.
func (o *HintOverlay) SetImage(image []byte) error {
	if len(image) == 0 {
		return fmt.Errorf("hint image is empty")
	}

	rc := C.updateOverlay(unsafe.Pointer(&image[0]), C.size_t(len(image)))
	if rc != 0 {
		return fmt.Errorf("update hint overlay")
	}
	return nil
}

// Run runs the overlay event loop until ctx is canceled.
func (o *HintOverlay) Run(ctx context.Context) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		C.stopOverlay()
	}()

	C.runOverlay()
	<-done
	return nil
}
