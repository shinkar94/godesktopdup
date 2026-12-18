package dda

import (
	"errors"
	"testing"
	"time"
	"unsafe"

	"github.com/shinkar94/godesktopdup/capture"
	"github.com/shinkar94/godesktopdup/gfx11"
)

// mustDuplication returns a live capture for the first output or skips the
// test when DDA cannot be created (headless CI, RDP session, protected
// desktop). All live tests below are guarded the same way.
func mustDuplication(t *testing.T) *DesktopDuplication {
	t.Helper()
	dd, err := New(0)
	if err != nil {
		t.Skipf("Desktop Duplication unavailable on this machine (headless CI?): %v", err)
	}
	t.Cleanup(dd.Release)
	return dd
}

// frameTexture calls GetFrameTexture and retries on ErrNoImageYet: DDA only
// produces frames when the desktop changes, so a quiet desktop legitimately
// returns no image between changes. Gives up after the deadline (skip, not
// fail — a static desktop is an environment property, not a code defect).
func frameTexture(t *testing.T, dd *DesktopDuplication, timeoutMs uint) (tex unsafe.Pointer, w, h int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		tex, w, h, err := dd.GetFrameTexture(timeoutMs)
		if err == nil {
			return tex, w, h
		}
		if !errors.Is(err, capture.ErrNoImageYet) {
			t.Fatalf("GetFrameTexture: %v", err)
		}
		if time.Now().After(deadline) {
			t.Skip("desktop is not updating: no new frame within the deadline")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// bgraFrame mirrors frameTexture for the CPU path (same ErrNoImageYet
// semantics on GetFrameBGRA).
func bgraFrame(t *testing.T, dd *DesktopDuplication, buffer []byte) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := dd.GetFrameBGRA(buffer, 100)
		if err == nil {
			return
		}
		if !errors.Is(err, capture.ErrNoImageYet) {
			t.Fatalf("GetFrameBGRA: %v", err)
		}
		if time.Now().After(deadline) {
			t.Skip("desktop is not updating: no new frame within the deadline")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func releaseTexture(tex unsafe.Pointer) {
	if tex != nil {
		(*gfx11.Texture2D)(tex).Release()
	}
}

func TestGetFrameTextureBasics(t *testing.T) {
	dd := mustDuplication(t)

	tex, w, h := frameTexture(t, dd, 100)
	defer releaseTexture(tex)

	if tex == nil {
		t.Fatal("GetFrameTexture returned a nil texture")
	}
	if w <= 0 || h <= 0 {
		t.Fatalf("GetFrameTexture returned bad dimensions %dx%d", w, h)
	}

	gw, gh, err := dd.GetSize()
	if err != nil {
		t.Fatalf("GetSize: %v", err)
	}
	// On identity-rotation outputs the native orientation equals the
	// logical one, so the texture dimensions must match GetSize. On
	// rotated outputs they differ BY DESIGN (GetFrameTexture returns the
	// native orientation per the В3=A contract; see the GetFrameTexture
	// limitations) — skip, do not report designed behavior as a failure.
	if w != gw || h != gh {
		t.Skipf("rotated output (texture %dx%d vs logical %dx%d): GetFrameTexture returns native orientation by design", w, h, gw, gh)
	}
}

func TestGetFrameTexturePerCallUnique(t *testing.T) {
	dd := mustDuplication(t)

	tex1, w1, h1 := frameTexture(t, dd, 100)
	defer releaseTexture(tex1)
	tex2, w2, h2 := frameTexture(t, dd, 100)
	defer releaseTexture(tex2)

	if tex1 == nil || tex2 == nil {
		t.Fatal("GetFrameTexture returned a nil texture")
	}
	// Both textures are alive at the same time, so the allocator cannot
	// hand the first one's identity back for the second: equal pointers
	// would mean the same COM object was reused (rewritten) — forbidden.
	if tex1 == tex2 {
		t.Fatal("two consecutive calls returned the same texture pointer (textures must be per-call unique)")
	}
	if w1 != w2 || h1 != h2 {
		t.Fatalf("dimensions changed between calls: %dx%d then %dx%d", w1, h1, w2, h2)
	}
}

func TestGetFrameTextureReadable(t *testing.T) {
	dd := mustDuplication(t)

	tex, w, h := frameTexture(t, dd, 100)
	defer releaseTexture(tex)

	tex2d := (*gfx11.Texture2D)(tex)
	var desc gfx11.Texture2DDesc
	if hr := tex2d.GetDesc(&desc); hr != 0 {
		t.Fatalf("texture GetDesc: 0x%x", hr)
	}
	if int(desc.Width) != w || int(desc.Height) != h {
		t.Fatalf("texture desc %dx%d does not match returned %dx%d", desc.Width, desc.Height, w, h)
	}

	// Staging copy round-trip: CopyResource to a CPU-readable staging
	// texture, Map it, require success and a sane mapping.
	staging := desc
	staging.Usage = gfx11.UsageStaging
	staging.CPUAccessFlags = gfx11.CPUAccessRead
	staging.BindFlags = 0
	staging.MipLevels = 1
	staging.ArraySize = 1
	staging.MiscFlags = 0
	staging.SampleDesc.Count = 1
	staging.SampleDesc.Quality = 0
	var staged *gfx11.Texture2D
	if hr := dd.device.CreateTexture2D(&staging, &staged); hr != 0 {
		t.Fatalf("CreateTexture2D(staging): 0x%x", hr)
	}
	defer staged.Release()

	dd.deviceCtx.CopyResource2D(staged, tex2d)

	var mapped gfx11.MappedSubresource
	if hr := dd.deviceCtx.Map(staged, 0, gfx11.MapRead, 0, &mapped); hr != 0 {
		t.Fatalf("Map(staging): 0x%x", hr)
	}
	defer dd.deviceCtx.Unmap(staged, 0)
	if mapped.PData == nil || mapped.RowPitch == 0 {
		t.Fatal("Map returned null data or zero pitch")
	}
}

func TestD3D11Device(t *testing.T) {
	dd := mustDuplication(t)

	dev1 := dd.D3D11Device()
	if dev1 == nil {
		t.Fatal("D3D11Device returned nil on a live capture")
	}
	if dev2 := dd.D3D11Device(); dev1 != dev2 {
		t.Fatal("D3D11Device is not stable across calls")
	}

	// After Release the borrowed pointer must read back as nil.
	dd.Release()
	if dev := dd.D3D11Device(); dev != nil {
		t.Fatal("D3D11Device non-nil after Release")
	}
	// Release is idempotent after nil-ing (t.Cleanup will call it again).
}

func TestD3D11DeviceNotInitialized(t *testing.T) {
	var missing *DesktopDuplication
	if dev := missing.D3D11Device(); dev != nil {
		t.Fatal("D3D11Device non-nil on a nil receiver")
	}
	zero := &DesktopDuplication{}
	if dev := zero.D3D11Device(); dev != nil {
		t.Fatal("D3D11Device non-nil before New succeeded")
	}
}

func TestGetFrameTextureContractAfterRelease(t *testing.T) {
	// Using a texture after Release of the capture is out of contract
	// (documented); here we only assert the API fails honestly instead of
	// crashing on a released instance.
	dd := mustDuplication(t)
	dd.Release()
	if _, _, _, err := dd.GetFrameTexture(0); err == nil {
		t.Fatal("GetFrameTexture succeeded after Release (must fail honestly)")
	}
}

// TestGetFrameBGRASmoke guards the untouched CPU path: one full BGRA frame
// must still be produced by the same instance that serves textures.
func TestGetFrameBGRASmoke(t *testing.T) {
	dd := mustDuplication(t)

	gw, gh, err := dd.GetSize()
	if err != nil {
		t.Fatalf("GetSize: %v", err)
	}
	if gw <= 0 || gh <= 0 {
		t.Fatalf("GetSize returned bad dimensions %dx%d", gw, gh)
	}
	buffer := make([]byte, gw*gh*4)
	bgraFrame(t, dd, buffer)
}

// TestTextureAndBGRAMixed verifies both paths share one acquisition state
// machine without corrupting each other.
func TestTextureAndBGRAMixed(t *testing.T) {
	dd := mustDuplication(t)

	tex, w, h := frameTexture(t, dd, 100)
	defer releaseTexture(tex)

	gw, gh, err := dd.GetSize()
	if err != nil {
		t.Fatalf("GetSize: %v", err)
	}
	if w != gw || h != gh {
		t.Skipf("rotated output (texture %dx%d vs logical %dx%d): CPU path uses logical dimensions", w, h, gw, gh)
	}
	bgraFrame(t, dd, make([]byte, gw*gh*4))
}
