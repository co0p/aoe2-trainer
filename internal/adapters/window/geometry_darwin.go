//go:build darwin && cgo

package window

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework ScreenCaptureKit -framework Foundation

#import <AppKit/AppKit.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#include <stdlib.h>

static int getGameWindowSize(int *outWidth, int *outHeight) {
	[NSApplication sharedApplication];
	__block int result = -1;
	dispatch_semaphore_t sem = dispatch_semaphore_create(0);

	[SCShareableContent getShareableContentExcludingDesktopWindows:NO onScreenWindowsOnly:NO completionHandler:^(SCShareableContent *content, NSError *error) {
		if (content != nil && content.windows != nil) {
			CGFloat bestArea = 0;
			SCWindow *bestWindow = nil;

			for (SCWindow *window in content.windows) {
				NSString *title = window.title;
				if (title != nil && [title containsString:@"Age of Empires"]) {
					CGFloat area = window.frame.size.width * window.frame.size.height;
					if (area > bestArea) {
						bestArea = area;
						bestWindow = window;
					}
				}
			}

			if (bestWindow != nil) {
				*outWidth = (int)bestWindow.frame.size.width;
				*outHeight = (int)bestWindow.frame.size.height;
				result = 0;
			}
		}
		dispatch_semaphore_signal(sem);
	}];

	dispatch_semaphore_wait(sem, DISPATCH_TIME_FOREVER);
	return result;
}
*/
import "C"

import "fmt"

func getGameWindowGeometry() (Geometry, error) {
	var width, height C.int
	result := C.getGameWindowSize(&width, &height)
	if result != 0 {
		return Geometry{}, fmt.Errorf("failed to find Age of Empires II window")
	}

	return Geometry{
		Width:  int32(width),
		Height: int32(height),
	}, nil
}
