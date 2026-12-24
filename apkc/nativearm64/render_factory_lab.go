//go:build linux && cgo && apkc_egl_lab

package nativearm64

func PlatformRenderBackendFactory() RenderBackendFactory {return NewLabEGLBackend}
