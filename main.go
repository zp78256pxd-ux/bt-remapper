package main

/*
#cgo LDFLAGS: -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>

CGEventRef eventCallback(
	CGEventTapProxy proxy,
	CGEventType type,
	CGEventRef event,
	void *refcon
);
*/
import "C"

import (
	"fmt"
	"unsafe"
)

//export eventCallback
func eventCallback(
	proxy C.CGEventTapProxy,
	typ C.CGEventType,
	event C.CGEventRef,
	ref unsafe.Pointer,
) C.CGEventRef {

	code := int(C.CGEventGetIntegerValueField(
		event,
		C.kCGKeyboardEventKeycode,
	))

	repeat := int(C.CGEventGetIntegerValueField(
		event,
		C.kCGKeyboardEventAutorepeat,
	))

	// ignore repeats
	if repeat == 1 {
		return C.CGEventRef(0)
	}

	if typ == C.kCGEventFlagsChanged {

		// Right Shift → Up
		if code == 60 {
			C.CGEventSetType(event, C.kCGEventKeyDown)
			C.CGEventSetIntegerValueField(
				event,
				C.kCGKeyboardEventKeycode,
				126,
			)
			return event
		}

		// Right Alt → Left
		if code == 61 {
			C.CGEventSetType(event, C.kCGEventKeyDown)
			C.CGEventSetIntegerValueField(
				event,
				C.kCGKeyboardEventKeycode,
				123,
			)
			return event
		}

		// Right Ctrl → Right
		if code == 62 {
			C.CGEventSetType(event, C.kCGEventKeyDown)
			C.CGEventSetIntegerValueField(
				event,
				C.kCGKeyboardEventKeycode,
				124,
			)
			return event
		}

		return C.CGEventRef(0)
	}

	if typ == C.kCGEventKeyDown {

		// PageDown → Down
		if code == 110 {
			C.CGEventSetIntegerValueField(
				event,
				C.kCGKeyboardEventKeycode,
				125,
			)
			return event
		}
	}

	return event
}

func main() {

	// do not crash when launched automatically
	if C.AXIsProcessTrusted() == 0 {
		fmt.Println("Accessibility permission missing")
		return
	}

	mask :=
		(1 << C.kCGEventKeyDown) |
			(1 << C.kCGEventFlagsChanged)

	tap := C.CGEventTapCreate(
		C.kCGSessionEventTap,
		C.kCGHeadInsertEventTap,
		0,
		C.CGEventMask(mask),
		C.CGEventTapCallBack(C.eventCallback),
		nil,
	)

	if tap == 0 {
		fmt.Println("Failed to create event tap")
		return
	}

	src := C.CFMachPortCreateRunLoopSource(
		C.kCFAllocatorDefault,
		tap,
		0,
	)

	C.CFRunLoopAddSource(
		C.CFRunLoopGetCurrent(),
		src,
		C.kCFRunLoopCommonModes,
	)

	C.CGEventTapEnable(tap, true)

	fmt.Println("Running")
	fmt.Println("RShift → Up")
	fmt.Println("RAlt → Left")
	fmt.Println("RCtrl → Right")
	fmt.Println("PageDown → Down")

	C.CFRunLoopRun()
}