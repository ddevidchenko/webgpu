//go:build !js

package wgpu

/*

#include <stdlib.h>
#include "./lib/wgpu.h"

extern void gowebgpu_request_device_callback_c(WGPURequestDeviceStatus status, WGPUDevice device, WGPUStringView message, void *userdata1, void *userdata2);
extern void gowebgpu_device_lost_callback_c(WGPUDevice const * device, WGPUDeviceLostReason reason, WGPUStringView message, void * userdata1, void * userdata2);

*/
import "C"
import (
	"errors"
	"runtime/cgo"
	"unsafe"
)

type Adapter struct {
	ref         C.WGPUAdapter
	instanceRef C.WGPUInstance
}

func (p *Adapter) EnumerateFeatures() []FeatureName {
	var supportedFeatures C.WGPUSupportedFeatures
	C.wgpuAdapterGetFeatures(p.ref, &supportedFeatures)
	defer C.wgpuSupportedFeaturesFreeMembers(supportedFeatures)
	if supportedFeatures.featureCount == 0 || supportedFeatures.features == nil {
		return nil
	}

	size := int(supportedFeatures.featureCount)
	features := make([]FeatureName, size)
	copy(features, unsafe.Slice((*FeatureName)(unsafe.Pointer(supportedFeatures.features)), size))
	return features
}

func (p *Adapter) GetLimits() SupportedLimits {
	var supportedLimits C.WGPULimits

	extras := (*C.WGPUNativeLimits)(C.malloc(C.size_t(unsafe.Sizeof(C.WGPUNativeLimits{}))))
	defer C.free(unsafe.Pointer(extras))
	supportedLimits.nextInChain = (*C.WGPUChainedStructOut)(unsafe.Pointer(extras))
	extras.chain.next = nil
	extras.chain.sType = C.WGPUSType_NativeLimits

	C.wgpuAdapterGetLimits(p.ref, &supportedLimits)
	limits := supportedLimits
	return SupportedLimits{
		Limits{
			MaxTextureDimension1D:                     uint32(limits.maxTextureDimension1D),
			MaxTextureDimension2D:                     uint32(limits.maxTextureDimension2D),
			MaxTextureDimension3D:                     uint32(limits.maxTextureDimension3D),
			MaxTextureArrayLayers:                     uint32(limits.maxTextureArrayLayers),
			MaxBindGroups:                             uint32(limits.maxBindGroups),
			MaxBindGroupsPlusVertexBuffers:            uint32(limits.maxBindGroupsPlusVertexBuffers),
			MaxBindingsPerBindGroup:                   uint32(limits.maxBindingsPerBindGroup),
			MaxDynamicUniformBuffersPerPipelineLayout: uint32(limits.maxDynamicUniformBuffersPerPipelineLayout),
			MaxDynamicStorageBuffersPerPipelineLayout: uint32(limits.maxDynamicStorageBuffersPerPipelineLayout),
			MaxSampledTexturesPerShaderStage:          uint32(limits.maxSampledTexturesPerShaderStage),
			MaxSamplersPerShaderStage:                 uint32(limits.maxSamplersPerShaderStage),
			MaxStorageBuffersPerShaderStage:           uint32(limits.maxStorageBuffersPerShaderStage),
			MaxStorageTexturesPerShaderStage:          uint32(limits.maxStorageTexturesPerShaderStage),
			MaxUniformBuffersPerShaderStage:           uint32(limits.maxUniformBuffersPerShaderStage),
			MaxUniformBufferBindingSize:               uint64(limits.maxUniformBufferBindingSize),
			MaxStorageBufferBindingSize:               uint64(limits.maxStorageBufferBindingSize),
			MinUniformBufferOffsetAlignment:           uint32(limits.minUniformBufferOffsetAlignment),
			MinStorageBufferOffsetAlignment:           uint32(limits.minStorageBufferOffsetAlignment),
			MaxVertexBuffers:                          uint32(limits.maxVertexBuffers),
			MaxBufferSize:                             uint64(limits.maxBufferSize),
			MaxVertexAttributes:                       uint32(limits.maxVertexAttributes),
			MaxVertexBufferArrayStride:                uint32(limits.maxVertexBufferArrayStride),
			MaxInterStageShaderVariables:              uint32(limits.maxInterStageShaderVariables),
			MaxColorAttachments:                       uint32(limits.maxColorAttachments),
			MaxColorAttachmentBytesPerSample:          uint32(limits.maxColorAttachmentBytesPerSample),
			MaxComputeWorkgroupStorageSize:            uint32(limits.maxComputeWorkgroupStorageSize),
			MaxComputeInvocationsPerWorkgroup:         uint32(limits.maxComputeInvocationsPerWorkgroup),
			MaxComputeWorkgroupSizeX:                  uint32(limits.maxComputeWorkgroupSizeX),
			MaxComputeWorkgroupSizeY:                  uint32(limits.maxComputeWorkgroupSizeY),
			MaxComputeWorkgroupSizeZ:                  uint32(limits.maxComputeWorkgroupSizeZ),
			MaxComputeWorkgroupsPerDimension:          uint32(limits.maxComputeWorkgroupsPerDimension),

			MaxPushConstantSize: uint32(extras.maxPushConstantSize),
		},
	}
}

func (p *Adapter) GetInfo() AdapterInfo {
	var info C.WGPUAdapterInfo

	C.wgpuAdapterGetInfo(p.ref, &info)

	return AdapterInfo{
		VendorId:          uint32(info.vendorID),
		VendorName:        goStringView(info.vendor),
		Architecture:      goStringView(info.architecture),
		DeviceId:          uint32(info.deviceID),
		Name:              goStringView(info.device),
		DriverDescription: goStringView(info.description),
		AdapterType:       AdapterType(info.adapterType),
		BackendType:       BackendType(info.backendType),
	}
}

func (p *Adapter) HasFeature(feature FeatureName) bool {
	hasFeature := C.wgpuAdapterHasFeature(p.ref, C.WGPUFeatureName(feature))
	return goBool(hasFeature)
}

type requestDeviceCb func(status RequestDeviceStatus, device *Device, message string)

//export gowebgpu_request_device_callback_go
func gowebgpu_request_device_callback_go(status C.WGPURequestDeviceStatus, device C.WGPUDevice, message C.WGPUStringView, userdata unsafe.Pointer, _userdata2 unsafe.Pointer) {
	handle := *(*cgo.Handle)(userdata)
	defer handle.Delete()
	cb, ok := handle.Value().(requestDeviceCb)
	if ok {
		cb(RequestDeviceStatus(status), &Device{ref: device}, goStringView(message))
	}
}

//export gowebgpu_device_lost_callback_go
func gowebgpu_device_lost_callback_go(_device *C.WGPUDevice, reason C.WGPUDeviceLostReason, message C.WGPUStringView, userdata unsafe.Pointer, _userdata2 unsafe.Pointer) {
	handle := *(*cgo.Handle)(userdata)
	defer handle.Delete()
	defer deleteAsyncHandle(handle)

	cb, ok := handle.Value().(DeviceLostCallback)
	if ok {
		cb(DeviceLostReason(reason), goStringView(message))
	}
}

func (p *Adapter) RequestDevice(descriptor *DeviceDescriptor) (*Device, error) {
	var desc *C.WGPUDeviceDescriptor = nil

	if descriptor != nil {
		desc = &C.WGPUDeviceDescriptor{}

		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer C.free(unsafe.Pointer(label))

			desc.label = cStringView(label)
		}

		requiredFeatureCount := len(descriptor.RequiredFeatures)
		if requiredFeatureCount != 0 {
			requiredFeatures := C.malloc(C.size_t(requiredFeatureCount) * C.size_t(unsafe.Sizeof(C.WGPUFeatureName(0))))
			defer C.free(requiredFeatures)

			requiredFeaturesSlice := unsafe.Slice((*FeatureName)(requiredFeatures), requiredFeatureCount)
			copy(requiredFeaturesSlice, descriptor.RequiredFeatures)

			desc.requiredFeatures = (*C.WGPUFeatureName)(requiredFeatures)
			desc.requiredFeatureCount = C.size_t(requiredFeatureCount)
		}

		if descriptor.RequiredLimits != nil {
			requiredLimits := (*C.WGPULimits)(C.malloc(C.size_t(unsafe.Sizeof(C.WGPULimits{}))))
			defer C.free(unsafe.Pointer(requiredLimits))

			l := descriptor.RequiredLimits.Limits
			*requiredLimits = C.WGPULimits{
				nextInChain:                               nil,
				maxTextureDimension1D:                     C.uint32_t(l.MaxTextureDimension1D),
				maxTextureDimension2D:                     C.uint32_t(l.MaxTextureDimension2D),
				maxTextureDimension3D:                     C.uint32_t(l.MaxTextureDimension3D),
				maxTextureArrayLayers:                     C.uint32_t(l.MaxTextureArrayLayers),
				maxBindGroups:                             C.uint32_t(l.MaxBindGroups),
				maxBindGroupsPlusVertexBuffers:            C.uint32_t(l.MaxBindGroupsPlusVertexBuffers),
				maxBindingsPerBindGroup:                   C.uint32_t(l.MaxBindingsPerBindGroup),
				maxDynamicUniformBuffersPerPipelineLayout: C.uint32_t(l.MaxDynamicUniformBuffersPerPipelineLayout),
				maxDynamicStorageBuffersPerPipelineLayout: C.uint32_t(l.MaxDynamicStorageBuffersPerPipelineLayout),
				maxSampledTexturesPerShaderStage:          C.uint32_t(l.MaxSampledTexturesPerShaderStage),
				maxSamplersPerShaderStage:                 C.uint32_t(l.MaxSamplersPerShaderStage),
				maxStorageBuffersPerShaderStage:           C.uint32_t(l.MaxStorageBuffersPerShaderStage),
				maxStorageTexturesPerShaderStage:          C.uint32_t(l.MaxStorageTexturesPerShaderStage),
				maxUniformBuffersPerShaderStage:           C.uint32_t(l.MaxUniformBuffersPerShaderStage),
				maxUniformBufferBindingSize:               C.uint64_t(l.MaxUniformBufferBindingSize),
				maxStorageBufferBindingSize:               C.uint64_t(l.MaxStorageBufferBindingSize),
				minUniformBufferOffsetAlignment:           C.uint32_t(l.MinUniformBufferOffsetAlignment),
				minStorageBufferOffsetAlignment:           C.uint32_t(l.MinStorageBufferOffsetAlignment),
				maxVertexBuffers:                          C.uint32_t(l.MaxVertexBuffers),
				maxBufferSize:                             C.uint64_t(l.MaxBufferSize),
				maxVertexAttributes:                       C.uint32_t(l.MaxVertexAttributes),
				maxVertexBufferArrayStride:                C.uint32_t(l.MaxVertexBufferArrayStride),
				maxInterStageShaderVariables:              C.uint32_t(l.MaxInterStageShaderVariables),
				maxColorAttachments:                       C.uint32_t(l.MaxColorAttachments),
				maxColorAttachmentBytesPerSample:          C.uint32_t(l.MaxColorAttachmentBytesPerSample),
				maxComputeWorkgroupStorageSize:            C.uint32_t(l.MaxComputeWorkgroupStorageSize),
				maxComputeInvocationsPerWorkgroup:         C.uint32_t(l.MaxComputeInvocationsPerWorkgroup),
				maxComputeWorkgroupSizeX:                  C.uint32_t(l.MaxComputeWorkgroupSizeX),
				maxComputeWorkgroupSizeY:                  C.uint32_t(l.MaxComputeWorkgroupSizeY),
				maxComputeWorkgroupSizeZ:                  C.uint32_t(l.MaxComputeWorkgroupSizeZ),
				maxComputeWorkgroupsPerDimension:          C.uint32_t(l.MaxComputeWorkgroupsPerDimension),
			}
			desc.requiredLimits = requiredLimits

			requiredLimitsExtras := (*C.WGPUNativeLimits)(C.malloc(C.size_t(unsafe.Sizeof(C.WGPUNativeLimits{}))))
			defer C.free(unsafe.Pointer(requiredLimitsExtras))

			requiredLimitsExtras.chain.next = nil
			requiredLimitsExtras.chain.sType = C.WGPUSType_NativeLimits
			requiredLimitsExtras.maxPushConstantSize = C.uint32_t(l.MaxPushConstantSize)

			desc.requiredLimits.nextInChain = (*C.WGPUChainedStructOut)(unsafe.Pointer(requiredLimitsExtras))
		}

		if descriptor.DeviceLostCallback != nil {
			handle := cgo.NewHandle(descriptor.DeviceLostCallback)
			desc.deviceLostCallbackInfo = C.WGPUDeviceLostCallbackInfo{
				nextInChain: nil,
				mode:        C.WGPUCallbackMode_AllowSpontaneous,
				callback:    C.WGPUDeviceLostCallback(C.gowebgpu_device_lost_callback_c),
				userdata1:   storeAsyncHandle(handle),
				userdata2:   nil,
			}
		}

		if descriptor.TracePath != "" {
			deviceExtras := (*C.WGPUDeviceExtras)(C.malloc(C.size_t(unsafe.Sizeof(C.WGPUDeviceExtras{}))))
			defer C.free(unsafe.Pointer(deviceExtras))

			deviceExtras.chain.next = nil
			deviceExtras.chain.sType = C.WGPUSType_DeviceExtras

			tracePath := C.CString(descriptor.TracePath)
			defer C.free(unsafe.Pointer(tracePath))

			deviceExtras.tracePath = cStringView(tracePath)

			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(deviceExtras))
		}
	}

	var status RequestDeviceStatus
	var device *Device
	completed := false

	var cb requestDeviceCb = func(s RequestDeviceStatus, d *Device, _ string) {
		status = s
		device = d
		completed = true
	}
	handle := cgo.NewHandle(cb)
	callbackInfo := C.WGPURequestDeviceCallbackInfo{
		nextInChain: nil,
		mode:        C.WGPUCallbackMode_AllowProcessEvents,
		callback:    C.WGPURequestDeviceCallback(C.gowebgpu_request_device_callback_c),
		userdata1:   unsafe.Pointer(&handle),
		userdata2:   nil,
	}
	future := C.wgpuAdapterRequestDevice(p.ref, desc, callbackInfo)
	_ = future
	for i := 0; i < 1024 && !completed; i++ {
		C.wgpuInstanceProcessEvents(p.instanceRef)
	}

	if !completed {
		handle.Delete()
		return nil, errors.New("failed to process device request")
	}
	if status != RequestDeviceStatusSuccess {
		return nil, errors.New("failed to request device")
	}

	return device, nil
}

func (p *Adapter) Release() {
	C.wgpuAdapterRelease(p.ref)
}
