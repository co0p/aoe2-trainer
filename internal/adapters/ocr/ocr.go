// Package ocr reads text from images using the macOS Vision framework.
package ocr

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework Vision

#import <Foundation/Foundation.h>
#import <Vision/Vision.h>
#include <stdlib.h>

static char* recognizeData(const void *bytes, size_t length) {
    @autoreleasepool {
        NSData *data = [NSData dataWithBytes:bytes length:length];
        VNImageRequestHandler *handler = [[VNImageRequestHandler alloc] initWithData:data options:@{}];

        VNRecognizeTextRequest *request = [[VNRecognizeTextRequest alloc] init];
        request.recognitionLevel = VNRequestTextRecognitionLevelAccurate;
        request.usesLanguageCorrection = NO;

        NSError *error = nil;
        if (![handler performRequests:@[request] error:&error]) {
            return NULL;
        }

        NSMutableArray<NSString *> *lines = [NSMutableArray array];
        for (VNRecognizedTextObservation *observation in request.results) {
            VNRecognizedText *text = [[observation topCandidates:1] firstObject];
            if (text != nil) {
                [lines addObject:text.string];
            }
        }

        NSString *joined = [lines componentsJoinedByString:@"\n"];
        return strdup([joined UTF8String]);
    }
}
*/
import "C"

import (
	"fmt"
	"os"
	"unsafe"
)

// RecognizeFile returns the text found in the image at path.
func RecognizeFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read image: %w", err)
	}
	return RecognizeImage(data)
}

// RecognizeImage returns the text found in an encoded image.
func RecognizeImage(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("empty image")
	}

	result := C.recognizeData(unsafe.Pointer(&data[0]), C.size_t(len(data)))
	if result == nil {
		return "", fmt.Errorf("ocr failed")
	}
	defer C.free(unsafe.Pointer(result))

	return C.GoString(result), nil
}
