package gfx11

import "github.com/shinkar94/godesktopdup/disp"

type Box struct {
	Left, Top, Front, Right, Bottom, Back uint32
}

type Texture2DDesc struct {
	Width          uint32
	Height         uint32
	MipLevels      uint32
	ArraySize      uint32
	Format         uint32
	SampleDesc     disp.SampleDesc
	Usage          Usage
	BindFlags      uint32
	CPUAccessFlags uint32
	MiscFlags      uint32
}

type Usage uint32

const (
	UsageDefault   Usage = 0
	UsageImmutable Usage = 1
	UsageDynamic   Usage = 2
	UsageStaging   Usage = 3
)

const (
	CPUAccessRead = 0x20000
	SDKVersion    = 7
)

// D3D11_BIND_FLAG values (d3d11.h) used when creating copy textures.
const (
	BindShaderResource = 0x8  // D3D11_BIND_SHADER_RESOURCE
	BindRenderTarget   = 0x20 // D3D11_BIND_RENDER_TARGET
)

// D3D11_MAP type for ID3D11DeviceContext::Map (d3d11.h).
const (
	MapRead = 1
)
