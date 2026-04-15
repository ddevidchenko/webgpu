//go:build !js

package wgpu

/*

#include "./lib/wgpu.h"

void gowebgpu_buffer_map_callback_c(WGPUMapAsyncStatus status, WGPUStringView message, void *userdata1, void *userdata2) {
  extern void gowebgpu_buffer_map_callback_go(WGPUMapAsyncStatus status, WGPUStringView message, void *userdata1, void *userdata2);
  gowebgpu_buffer_map_callback_go(status, message, userdata1, userdata2);
}

void gowebgpu_request_adapter_callback_c(WGPURequestAdapterStatus status, WGPUAdapter adapter, WGPUStringView message, void *userdata1, void *userdata2) {
  extern void gowebgpu_request_adapter_callback_go(WGPURequestAdapterStatus status, WGPUAdapter adapter, WGPUStringView message, void *userdata1, void *userdata2);
  gowebgpu_request_adapter_callback_go(status, adapter, message, userdata1, userdata2);
}

void gowebgpu_request_device_callback_c(WGPURequestDeviceStatus status, WGPUDevice device, WGPUStringView message, void *userdata1, void *userdata2) {
  extern void gowebgpu_request_device_callback_go(WGPURequestDeviceStatus status, WGPUDevice device, WGPUStringView message, void *userdata1, void *userdata2);
  gowebgpu_request_device_callback_go(status, device, message, userdata1, userdata2);
}

void gowebgpu_device_lost_callback_c(WGPUDevice const * device, WGPUDeviceLostReason reason, WGPUStringView message, void * userdata1, void * userdata2) {
  extern void gowebgpu_device_lost_callback_go(WGPUDevice const * device, WGPUDeviceLostReason reason, WGPUStringView message, void * userdata1, void * userdata2);
  gowebgpu_device_lost_callback_go(device, reason, message, userdata1, userdata2);
}

void gowebgpu_error_callback_c(WGPUErrorType type, WGPUStringView message, void * userdata1, void * userdata2) {
  (void)message;
  (void)userdata1;
  (void)userdata2;
  if (type == WGPUErrorType_NoError) {
    return;
  }
}

void gowebgpu_pop_error_callback_c(WGPUPopErrorScopeStatus status, WGPUErrorType type, WGPUStringView message, void * userdata1, void * userdata2) {
  (void)status;
  (void)message;
  (void)userdata1;
  (void)userdata2;
  if (type == WGPUErrorType_NoError) {
    return;
  }
}

void gowebgpu_queue_work_done_callback_c(WGPUQueueWorkDoneStatus status, void * userdata1, void * userdata2) {
  extern void gowebgpu_queue_work_done_callback_go(WGPUQueueWorkDoneStatus status, void * userdata1, void * userdata2);
  gowebgpu_queue_work_done_callback_go(status, userdata1, userdata2);
}

*/
import "C"
