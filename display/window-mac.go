package display

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>
#import <stdlib.h>
#include <stdint.h>
#include <string.h>
#include <float.h>

// Keep a reference to the text view so we can update it later
static NSTextView *outputView = nil;

// Needed for the canvas
static NSImageView *canvasView = nil;

// Create and configure the native macOS window.
static void openNativeWindow(void) {
    @autoreleasepool {

        [NSApplication sharedApplication];

        // Make the application behave like a normal desktop app
        [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];

        // Create a 900 x 600 window
        NSRect frame = NSMakeRect(0, 0, 900, 600);

        // Enable the title bar, close, minimize, and resize buttons
        NSWindowStyleMask style =
            NSWindowStyleMaskTitled |
            NSWindowStyleMaskClosable |
            NSWindowStyleMaskMiniaturizable |
            NSWindowStyleMaskResizable;

        NSWindow *window = [[NSWindow alloc]
            initWithContentRect:frame
                      styleMask:style
                        backing:NSBackingStoreBuffered
                          defer:NO];

        // Set the title displayed in the window's title bar
        [window setTitle:@"My Adventure"];

        // Center the window on the screen
        [window center];

        // Create horizontal container.
        NSStackView *contentStack = [[NSStackView alloc] init];

        [contentStack setOrientation:
            NSUserInterfaceLayoutOrientationHorizontal];

        [contentStack setAlignment:NSLayoutAttributeTop];
        [contentStack setSpacing:10];
        [contentStack setDistribution:NSStackViewDistributionFill];

        [contentStack setFrame:NSMakeRect(20, 20, 860, 540)];

        [contentStack setAutoresizingMask:
            NSViewWidthSizable | NSViewHeightSizable];

        // Create the scroll view.
        NSScrollView *scrollView = [[NSScrollView alloc]
            initWithFrame:NSMakeRect(0, 0, 650, 540)];

        // Display a vertical scrollbar when needed
        [scrollView setHasVerticalScroller:YES];

        [scrollView setHasHorizontalScroller:NO];
        [scrollView setAutohidesScrollers:YES];

        // Allow the scroll view to resize with the window
        [scrollView setAutoresizingMask: NSViewWidthSizable | NSViewHeightSizable];

        // Create text view.
        outputView = [[NSTextView alloc] initWithFrame:NSMakeRect(0, 0, 650, 540)];

        // The player can select and copy text, but not edit it
        [outputView setEditable:NO];
        [outputView setSelectable:YES];

        // Make the text area grow vertically as text is added
        [outputView setVerticallyResizable:YES];
        [outputView setHorizontallyResizable:NO];

        // Sets a white font
        [outputView setFont:[NSFont systemFontOfSize:15]];
        [outputView setTextColor:[NSColor whiteColor]];

        // Creates a grayscale color with 12% white (a very dark gray) for the background
        [outputView setBackgroundColor:
            [NSColor colorWithWhite:0.12 alpha:1.0]];

        [outputView setDrawsBackground:YES];

        // Give the text some space around its edges
        [outputView setTextContainerInset:NSMakeSize(8, 8)];

        // Configure text wrapping.
        [[outputView textContainer] setWidthTracksTextView:YES];

        [[outputView textContainer] setContainerSize:
            NSMakeSize(650, CGFLOAT_MAX)];

        // Put text view inside scroll view.
        [scrollView setDocumentView:outputView];

        // Create graphics canvas.
        canvasView = [[NSImageView alloc]
            initWithFrame:NSMakeRect(0, 0, 200, 200)];

        [canvasView setImageScaling:
            NSImageScaleProportionallyUpOrDown];

        [canvasView setTranslatesAutoresizingMaskIntoConstraints:NO];

        [[canvasView widthAnchor]
            constraintEqualToConstant:200].active = YES;

        [[canvasView heightAnchor]
            constraintEqualToConstant:200].active = YES;

        // Add both views to horizontal container.
        [contentStack addArrangedSubview:scrollView];
        [contentStack addArrangedSubview:canvasView];

        // Add container to window.
        [[window contentView] addSubview:contentStack];

        // Show window.
        [window makeKeyAndOrderFront:nil];

        [NSApp activateIgnoringOtherApps:YES];
    }
}

// Append a line of text to the game's output area
static void appendNativeText(const char *message) {
    @autoreleasepool {
        if (outputView == nil || message == NULL) {
            return;
        }

        // Convert the UTF-8 text received from Go into an NSString
        NSString *text = [NSString stringWithUTF8String:message];

        if (text == nil) {
            return;
        }

        // Append the message and a white newline to the existing content
        NSAttributedString *line = [[NSAttributedString alloc]
            initWithString:[text stringByAppendingString:@"\n"]
                attributes:@{
                    NSForegroundColorAttributeName: [NSColor whiteColor]
                }];
        [[outputView textStorage] appendAttributedString:line];

        // Scroll down so the newest message is visible
        [outputView scrollRangeToVisible:
            NSMakeRange([[outputView string] length], 0)];
    }
}

static void drawNativeCanvas(const uint32_t *pixels, int width, int height) {

    if (pixels == NULL || width <= 0 || height <= 0) {
        return;
    }

    // Copy pixel data before scheduling the UI update
    NSData *pixelData = [NSData dataWithBytes:pixels length:width * height * 4];

    dispatch_async(dispatch_get_main_queue(), ^{

        if (canvasView == nil) {
            return;
        }

        // Create the bitmap
        NSBitmapImageRep *bitmap = [[NSBitmapImageRep alloc]
            initWithBitmapDataPlanes:NULL
            pixelsWide:width
            pixelsHigh:height
            bitsPerSample:8
            samplesPerPixel:4
            hasAlpha:YES
            isPlanar:NO
            colorSpaceName:NSDeviceRGBColorSpace
            bitmapFormat:NSBitmapFormatAlphaNonpremultiplied
            bytesPerRow:width * 4
            bitsPerPixel:32];

        // Convert RGBA pixels into the bitmap's memory
        unsigned char *destination = [bitmap bitmapData];
        const uint32_t *source = (const uint32_t *)[pixelData bytes];

        for (int i = 0; i < width * height; i++) {

            uint32_t color = source[i];

            uint8_t r = (color >> 16) & 0xFF;
            uint8_t g = (color >> 8) & 0xFF;
            uint8_t b = color & 0xFF;

            destination[i * 4 + 0] = r;
            destination[i * 4 + 1] = g;
            destination[i * 4 + 2] = b;
            destination[i * 4 + 3] = 255;
        }

        // Create the image
        NSImage *image = [[NSImage alloc] initWithSize:NSMakeSize(width, height)];

        [image addRepresentation:bitmap];

        // Display it
        [canvasView setImage:image];
    });
}


// Start Cocoa's event loop
// This call remains active while the application is running
static void runNativeApplication(void) {
    [NSApp run];
}

// Show a modal prompt and return the user's typed text
static char *promptNativeText(const char *prompt) {
    @autoreleasepool {
        NSAlert *alert = [[NSAlert alloc] init];

        [alert setMessageText:[NSString stringWithUTF8String:prompt]];
        [alert addButtonWithTitle:@"OK"];

        NSTextField *field = [[NSTextField alloc]
            initWithFrame:NSMakeRect(0, 0, 200, 24)];

        [alert setAccessoryView:field];

        [alert runModal];

        NSString *result = [field stringValue];

        return strdup([result UTF8String]);
    }
}

static char *promptNativeTextSync(const char *prompt) {
    __block char *result = NULL;

    char *promptCopy = strdup(prompt);

    dispatch_sync(dispatch_get_main_queue(), ^{
        result = (char *)promptNativeText(promptCopy);
    });

    free(promptCopy);

    return result;
}

static void appendNativeTextAsync(const char *message) {
    char *messageCopy = strdup(message);

    dispatch_async(dispatch_get_main_queue(), ^{
        appendNativeText(messageCopy);
        free(messageCopy);
    });
}
*/
import "C"

import "unsafe"

// OpenWindow creates the native macOS window
// It sets up the UI but does not start the event loop
func OpenWindow() {
    C.openNativeWindow()
}

// Printdisplay schedules a text update on Cocoa's main thread
func Printdisplay(message string) {
    cMessage := C.CString(message)
    defer C.free(unsafe.Pointer(cMessage))

    C.appendNativeTextAsync(cMessage)
}

// Run starts the native application's event loop
// Call this after creating the window
func Run() {
    C.runNativeApplication()
}

// Input displays a modal prompt on Cocoa's main thread
// Must be called from a goroutine other than the main OS thread
func Input(prompt string) string {
    cPrompt := C.CString(prompt)
    defer C.free(unsafe.Pointer(cPrompt))

    cResult := C.promptNativeTextSync(cPrompt)
    defer C.free(unsafe.Pointer(cResult))

    return C.GoString(cResult)
}

// DrawCanvas displays an RGBA pixel array in the native canvas
func DrawCanvas(pixels []uint32, width, height int) {

    if width <= 0 || height <= 0 || len(pixels) != width*height {
        return
    }

    C.drawNativeCanvas(
        (*C.uint32_t)(unsafe.Pointer(&pixels[0])),
        C.int(width),
        C.int(height),
    )
}