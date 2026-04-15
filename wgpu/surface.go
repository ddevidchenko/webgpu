//go:build !js

package wgpu

/*

#include <stdlib.h>
#include "./lib/wgpu.h"

extern void gowebgpu_pop_error_callback_c(WGPUPopErrorScopeStatus status, WGPUErrorType type, WGPUStringView message, void * userdata1, void * userdata2);

static inline void gowebgpu_surface_pop_error_scope(WGPUDevice device, void * error_userdata) {
	WGPUPopErrorScopeCallbackInfo callbackInfo = {
		.nextInChain = NULL,
		.mode = WGPUCallbackMode_AllowSpontaneous,
		.callback = gowebgpu_pop_error_callback_c,
		.userdata1 = error_userdata,
		.userdata2 = NULL,
	};
	wgpuDevicePopErrorScope(device, callbackInfo);
}

static inline WGPUTexture gowebgpu_surface_get_current_texture(WGPUSurface surface, WGPUDevice device, WGPUSurfaceGetCurrentTextureStatus * status_out, void * error_userdata) {
	WGPUSurfaceTexture ref = {0};
	wgpuDevicePushErrorScope(device, WGPUErrorFilter_Validation);
	wgpuSurfaceGetCurrentTexture(surface, &ref);
	if (status_out != NULL) {
		*status_out = ref.status;
	}
	gowebgpu_surface_pop_error_scope(device, error_userdata);
	return ref.texture;
}

*/
import "C"
import (
	"errors"
	"runtime/cgo"
	"unsafe"
)

type Surface struct {
	deviceRef C.WGPUDevice
	ref       C.WGPUSurface
}

func (p *Surface) GetCapabilities(adapter *Adapter) (ret SurfaceCapabilities) {
	var caps C.WGPUSurfaceCapabilities
	C.wgpuSurfaceGetCapabilities(p.ref, adapter.ref, &caps)

	if caps.alphaModeCount == 0 && caps.formatCount == 0 && caps.presentModeCount == 0 {
		return
	}
	if caps.formatCount > 0 {
		caps.formats = (*C.WGPUTextureFormat)(C.malloc(C.size_t(unsafe.Sizeof(C.WGPUTextureFormat(0))) * caps.formatCount))
		defer C.free(unsafe.Pointer(caps.formats))
	}
	if caps.presentModeCount > 0 {
		caps.presentModes = (*C.WGPUPresentMode)(C.malloc(C.size_t(unsafe.Sizeof(C.WGPUPresentMode(0))) * caps.presentModeCount))
		defer C.free(unsafe.Pointer(caps.presentModes))
	}
	if caps.alphaModeCount > 0 {
		caps.alphaModes = (*C.WGPUCompositeAlphaMode)(C.malloc(C.size_t(unsafe.Sizeof(C.WGPUCompositeAlphaMode(0))) * caps.alphaModeCount))
		defer C.free(unsafe.Pointer(caps.alphaModes))
	}

	C.wgpuSurfaceGetCapabilities(p.ref, adapter.ref, &caps)

	if caps.formatCount > 0 {
		formatsTmp := unsafe.Slice((*TextureFormat)(caps.formats), caps.formatCount)
		ret.Formats = make([]TextureFormat, caps.formatCount)
		copy(ret.Formats, formatsTmp)
	}
	if caps.presentModeCount > 0 {
		presentModesTmp := unsafe.Slice((*PresentMode)(caps.presentModes), caps.presentModeCount)
		ret.PresentModes = make([]PresentMode, caps.presentModeCount)
		copy(ret.PresentModes, presentModesTmp)
	}
	if caps.alphaModeCount > 0 {
		alphaModesTmp := unsafe.Slice((*CompositeAlphaMode)(caps.alphaModes), caps.alphaModeCount)
		ret.AlphaModes = make([]CompositeAlphaMode, caps.alphaModeCount)
		copy(ret.AlphaModes, alphaModesTmp)
	}

	return
}

func (p *Surface) Configure(adapter *Adapter, device *Device, config *SurfaceConfiguration) {
	p.deviceRef = device.ref

	var cfg *C.WGPUSurfaceConfiguration
	if config != nil {
		cfg = &C.WGPUSurfaceConfiguration{
			device:      p.deviceRef,
			format:      C.WGPUTextureFormat(config.Format),
			usage:       C.WGPUTextureUsage(config.Usage),
			alphaMode:   C.WGPUCompositeAlphaMode(config.AlphaMode),
			width:       C.uint32_t(config.Width),
			height:      C.uint32_t(config.Height),
			presentMode: C.WGPUPresentMode(config.PresentMode),
		}
		viewFormatCount := len(config.ViewFormats)
		if viewFormatCount > 0 {
			viewFormats := C.malloc(C.size_t(unsafe.Sizeof(C.WGPUTextureFormat(0))) * C.size_t(viewFormatCount))
			defer C.free(viewFormats)

			viewFormatsSlice := unsafe.Slice((*TextureFormat)(viewFormats), viewFormatCount)
			copy(viewFormatsSlice, config.ViewFormats)

			cfg.viewFormatCount = C.size_t(viewFormatCount)
			cfg.viewFormats = (*C.WGPUTextureFormat)(viewFormats)
		}
	}

	C.wgpuSurfaceConfigure(p.ref, cfg)
}

// NOTE: you should typically not call [Texture.Release] on the returned texture.
// Instead, you should call [TextureView.Release] on any [TextureView] you create from it.
func (p *Surface) GetCurrentTexture() (*Texture, error) {
	var err error = nil
	var cb errorCallback = func(_ ErrorType, message string) {
		err = errors.New("wgpu.(*Surface).GetCurrentTexture(): " + message)
	}
	errorCallbackHandle := cgo.NewHandle(cb)
	defer errorCallbackHandle.Delete()

	var status C.WGPUSurfaceGetCurrentTextureStatus
	ref := C.gowebgpu_surface_get_current_texture(
		p.ref,
		p.deviceRef,
		&status,
		unsafe.Pointer(errorCallbackHandle),
	)
	if err != nil {
		if ref != nil {
			C.wgpuTextureRelease(ref)
		}
		return nil, err
	}

	if status != C.WGPUSurfaceGetCurrentTextureStatus_SuccessOptimal && status != C.WGPUSurfaceGetCurrentTextureStatus_SuccessSuboptimal {
		if ref != nil {
			C.wgpuTextureRelease(ref)
		}
		return nil, errors.New("wgpu.(*Surface).GetCurrentTexture(): surface status " + SurfaceGetCurrentTextureStatus(status).String())
	}

	C.wgpuDeviceAddRef(p.deviceRef)
	return &Texture{p.deviceRef, ref}, nil
}

func (p *Surface) Present() {
	C.wgpuSurfacePresent(p.ref)
}

func (p *Surface) Release() {
	C.wgpuSurfaceRelease(p.ref)
}
