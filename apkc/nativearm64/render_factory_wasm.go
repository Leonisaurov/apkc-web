//go:build js && wasm

package nativearm64

func PlatformRenderBackendFactory() RenderBackendFactory {return NewWebGL2Backend}
