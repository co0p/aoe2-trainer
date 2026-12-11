//go:build linux && cgo

package window

/*
#cgo LDFLAGS: -lX11

#include <X11/Xlib.h>
#include <X11/Xatom.h>
#include <stdlib.h>
#include <string.h>

static int getGameWindowSize(int *outWidth, int *outHeight) {
	Display *display = XOpenDisplay(NULL);
	if (display == NULL) {
		return -1;
	}

	Window rootWindow = DefaultRootWindow(display);
	Window activeWindow;
	int status = 0;

	// Try to get the active window using _NET_ACTIVE_WINDOW
	Atom netActiveWindowAtom = XInternAtom(display, "_NET_ACTIVE_WINDOW", False);
	Atom actualType;
	int actualFormat;
	unsigned long nItems, bytesAfter;
	unsigned char *prop = NULL;

	if (XGetWindowProperty(display, rootWindow, netActiveWindowAtom, 0, 1, False,
	                       XA_WINDOW, &actualType, &actualFormat, &nItems,
	                       &bytesAfter, &prop) == Success && nItems > 0) {
		activeWindow = *(Window *)prop;
		XFree(prop);
	} else {
		// Fall back to querying all windows for "Age of Empires"
		XFree(prop);
		XCloseDisplay(display);
		return -1;
	}

	// Get the geometry of the active window
	XWindowAttributes attrs;
	if (XGetWindowAttributes(display, activeWindow, &attrs) != 0) {
		*outWidth = attrs.width;
		*outHeight = attrs.height;
		status = 0;
	} else {
		status = -1;
	}

	XCloseDisplay(display);
	return status;
}
*/
import "C"

import "fmt"

func getGameWindowGeometry() (Geometry, error) {
	var width, height C.int
	result := C.getGameWindowSize(&width, &height)
	if result != 0 {
		return Geometry{}, fmt.Errorf("failed to query game window dimensions on Linux (is X11 available?)")
	}

	return Geometry{
		Width:  int32(width),
		Height: int32(height),
	}, nil
}
