//go:build darwin && cgo

// SMAppService（macOS 13+）登录项：以 .app 自身身份注册，系统设置「登录项」里显示
// 正确的名称与图标，用户在系统设置中关闭后也能如实读回。仅在 .app 包内运行时可用。
package autostart

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework ServiceManagement
#import <Foundation/Foundation.h>
#import <ServiceManagement/ServiceManagement.h>
#include <stdlib.h>
#include <string.h>

// 与 Go 侧共用的状态码
enum { SM_UNAVAILABLE = 0, SM_NOT_REGISTERED = 1, SM_ENABLED = 2, SM_REQUIRES_APPROVAL = 3 };

// smStatus 返回主应用登录项的当前状态。
static int smStatus(void) {
	if (@available(macOS 13.0, *)) {
		switch ([SMAppService mainAppService].status) {
			case SMAppServiceStatusEnabled:          return SM_ENABLED;
			case SMAppServiceStatusRequiresApproval: return SM_REQUIRES_APPROVAL;
			default:                                 return SM_NOT_REGISTERED;
		}
	}
	return SM_UNAVAILABLE;
}

// smSet 注册或注销主应用登录项；失败时把系统给出的原因写入 *outMsg（需调用方 free）。
static int smSet(int enable, char **outMsg) {
	if (@available(macOS 13.0, *)) {
		@autoreleasepool {
			SMAppService *svc = [SMAppService mainAppService];
			NSError *err = nil;
			BOOL ok;
			if (enable) {
				ok = [svc registerAndReturnError:&err];
			} else if (svc.status == SMAppServiceStatusNotRegistered || svc.status == SMAppServiceStatusNotFound) {
				ok = YES; // 本就未注册，视为成功
			} else {
				ok = [svc unregisterAndReturnError:&err];
			}
			if (!ok && err != nil) {
				*outMsg = strdup(err.localizedDescription.UTF8String);
			}
			return ok ? 1 : 0;
		}
	}
	*outMsg = strdup("SMAppService 需要 macOS 13 及以上");
	return 0;
}

// smOpenSettings 打开系统设置的「登录项」页，供用户批准被拦下的登录项。
static void smOpenSettings(void) {
	if (@available(macOS 13.0, *)) {
		[SMAppService openSystemSettingsLoginItems];
	}
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// smState 是主应用登录项的状态。
type smState int

const (
	smUnavailable smState = iota
	smNotRegistered
	smEnabled
	smRequiresApproval
)

// smStatus 读取主应用登录项状态。
func smStatus() smState { return smState(C.smStatus()) }

// smSet 注册（enable=true）或注销主应用登录项，失败时带上系统给出的原因。
func smSet(enable bool) error {
	var msg *C.char
	on := C.int(0)
	if enable {
		on = 1
	}
	ok := C.smSet(on, &msg)
	if msg != nil {
		defer C.free(unsafe.Pointer(msg))
	}
	if ok != 0 {
		return nil
	}
	if msg != nil {
		return errors.New(C.GoString(msg))
	}
	return errors.New("系统未给出原因")
}

// smOpenSettings 打开系统设置的「登录项」页。
func smOpenSettings() { C.smOpenSettings() }
