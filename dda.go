package dda

import (
	"fmt"
	"unsafe"

	"github.com/shinkar94/godesktopdup/capture"
	"github.com/shinkar94/godesktopdup/gfx11"
)

type DesktopDuplication struct {
	device    *gfx11.Device
	deviceCtx *gfx11.DeviceContext
	capture   *capture.ScreenCapture
}

func New(outputIndex uint) (*DesktopDuplication, error) {
	device, deviceCtx, localOutput, err := gfx11.NewDeviceForOutput(outputIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to create device: %w", err)
	}

	sc, err := capture.NewScreenCapture(device, deviceCtx, localOutput)
	if err != nil {
		device.Release()
		deviceCtx.Release()
		return nil, fmt.Errorf("failed to create screen capture: %w", err)
	}

	return &DesktopDuplication{
		device:    device,
		deviceCtx: deviceCtx,
		capture:   sc,
	}, nil
}

func (dd *DesktopDuplication) GetFrameBGRA(buffer []byte, timeoutMs uint) error {
	return dd.capture.GetFrameBGRA(buffer, timeoutMs)
}


func (dd *DesktopDuplication) GetFrameTexture(timeoutMs uint) (tex unsafe.Pointer /*ID3D11Texture2D**/, w, h int, err error) {
	if dd == nil || dd.capture == nil {
		return nil, 0, 0, fmt.Errorf("capture is not initialized (New not called or Release already called)")
	}
	t, w, h, err := dd.capture.GetFrameTexture(timeoutMs)
	if err != nil {
		return nil, 0, 0, err
	}
	return unsafe.Pointer(t), w, h, nil
}

func (dd *DesktopDuplication) D3D11Device() unsafe.Pointer {
	if dd == nil || dd.device == nil {
		return nil
	}
	return unsafe.Pointer(dd.device)
}

func (dd *DesktopDuplication) GetSize() (int, int, error) {
	bounds, err := dd.capture.GetBounds()
	if err != nil {
		return 0, 0, err
	}
	return int(bounds.Right - bounds.Left), int(bounds.Bottom - bounds.Top), nil
}

func (dd *DesktopDuplication) GetBounds() (int, int, int, int, error) {
	bounds, err := dd.capture.GetBounds()
	if err != nil {
		return 0, 0, 0, 0, err
	}
	return int(bounds.Left), int(bounds.Top), int(bounds.Right), int(bounds.Bottom), nil
}

func (dd *DesktopDuplication) SetMonitorBounds(left, top, right, bottom int) {
	dd.capture.SetMonitorBounds(int32(left), int32(top), int32(right), int32(bottom))
}

// SetCaptureCursor enables or disables cursor capture.
func (dd *DesktopDuplication) SetCaptureCursor(enabled bool) {
	dd.capture.SetCaptureCursor(enabled)
}

func (dd *DesktopDuplication) Release() {
	if dd.capture != nil {
		dd.capture.Release()
		dd.capture = nil
	}
	if dd.deviceCtx != nil {
		dd.deviceCtx.Release()
		dd.deviceCtx = nil
	}
	if dd.device != nil {
		dd.device.Release()
		dd.device = nil
	}
}
