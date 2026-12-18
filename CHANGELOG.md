# Changelog

## v0.4.0 (uncommitted — under review)

### Added
- `DesktopDuplication.GetFrameTexture(timeoutMs uint) (tex unsafe.Pointer, w, h int, err error)` — additive GPU-texture capture seam (Phase B of the goencode v2 hardware path; capture stays a generic BGRA-texture provider, VP/color conversion belongs to the encoder). Acquires the next frame within `timeoutMs` and returns a fresh **default-usage BGRA texture copy** of the desktop surface, allocated per call on the capture device (`CopyResource` within one device): the duplication resource is Released before the next `AcquireNextFrame`, so the caller receives a held copy, never the duplication surface. Two consecutive calls return two independently allocated textures (never rewritten). The caller owns the texture and Releases it via its `IUnknown` vtbl — safe to Release right after the consumer's synchronous GPU submission returns (D3D11 defers destruction until queued GPU work completes). Timeout/no-frame semantics match `GetFrameBGRA` (`capture.ErrNoImageYet` on timeout or a mouse-only update; other failures wrap `errors.ResultCode`, e.g. `ErrorAccessLost`).
- `DesktopDuplication.D3D11Device() unsafe.Pointer` — exposes the capture's `ID3D11Device` (created by `gfx11.NewDeviceForOutput` on the adapter that owns the output, retained since `New`, released in `Release`). Borrowed pointer: valid until `Release`; nil on a zero-value instance and after `Release`. Intended for same-adapter GPU consumers (goencode v0.5.0 attaches it as the MF device manager).
- `gfx11`: `DeviceContext.Map`/`Unmap` + `MappedSubresource` and the `BindShaderResource`/`BindRenderTarget`/`MapRead` constants (values from d3d11.h; used by the guarded tests' staging round-trip, available to consumers). No new IIDs were needed — the proven `gfx11.IID_Texture2D` literal (`{6f15aaf2-d208-4e89-9ab4-489535d34f9c}` = `IID_ID3D11Texture2D`) already served the CPU path's `QueryInterface`.
- Guarded live tests (`dda_test.go`, first test files in the repo): texture basics vs `GetSize`, per-call pointer uniqueness, staging readback round-trip (`Map`/`Unmap`), device stability and nil contracts, honest post-`Release` failure, CPU-path smoke, mixed texture+BGRA on one instance. All skip cleanly when DDA/duplicate creation fails (headless CI). windows/386 build unaffected (no new arch tags; verified `GOARCH=386 go build` + `go vet`).

### Limitations (documented contract, by design)
- The mouse cursor is NOT composited into `GetFrameTexture` frames (owner decision: overlay client-side; `SetCaptureCursor` does not affect the texture path).
- The rotation transform is NOT applied: on a rotated output the texture is the desktop image in the panel's NATIVE orientation and `w/h` are the native-orientation dimensions; `GetSize` keeps returning the logical size. Consumers needing logical orientation or the cursor keep the CPU `GetFrameBGRA` path.
- Using a returned texture after the capture's `Release` is out of contract (the device pointer dies with the capture); the public API fails honestly instead of crashing on a released instance.

## v0.3.1 (uncommitted — under review)

### Added
- `disp.Output.GetDesc` — fills `DXGI_OUTPUT_DESC` (device name, desktop coordinates, rotation); needed for diagnostics on rotated panels. (Accidentally omitted from the v0.3.0 tag.)

## v0.3.0 (uncommitted — under review) (uncommitted — under review)

### Fixed
- **Rotated outputs with the desktop image in system memory** (`MapDesktopSurface` path): the mapped surface is in the panel's NATIVE orientation (e.g. portrait rows on a landscape desktop — Bay Trail tablets), while the code copied it linearly into a landscape-shaped buffer — producing interlaced garbage frames on every rotated output. The system-memory path now transposes the frame per the DXGI rotation value (270/90/180), with the native extent re-sliced correctly (the mapped data has `logicalWidth` rows at `pitch = logicalHeight*4`). Verified on a real Bay Trail tablet (1280×800 landscape desktop, rotation 270): clean stream in both orientations; unchanged on identity-rotation machines.
- **Rotation constants shifted vs DXGI** (`disp.ModeRotation`): `Identity` was 0 and `Rotate270` was 3, while DXGI defines UNSPECIFIED=0, IDENTITY=1, ROTATE90=2, ROTATE180=3, ROTATE270=4. With the shifted values the rotation handling branched on wrong modes. Now aligned with DXGI.
- **windows/386 compilation**: the giant-array pointer-cast idiom (`*[1<<30]uint32`) exceeds the 32-bit address space; replaced with `unsafe.Slice` via a shared `viewU32` helper (identical behavior).

### Added
- GitHub Actions: CI (gofmt/vet/build on windows/amd64 + windows/386) and tag-driven Release workflow.
- NOTE: `disp.Output.GetDesc` was accidentally OMITTED from the v0.3.0 tag (present in the working tree, missed in the transfer) — it ships in v0.3.1.

### Notes
- The lab-validated cursor anti-ghost rework is intentionally NOT part of this release (unverified state) — it will follow in a separate version.

## v0.2.1 (uncommitted — under review)

### Fixed
- **Rotate180 in `copyRotatedFrame`** — the branch was a copy-paste of Rotate90 (transpose instead of a 180° flip). 180° now correctly mirrors the frame on both axes.
- **Runtime rotation changes** — `sc.rotation` used to be fixed on the first frame (`sc.rotation == 0`) and never updated. Now a changed `ModeRotation` invalidates the size caches and forces a full frame copy.

### Changed
- Removed the dead `needsSwizzle` field (written but never read).
