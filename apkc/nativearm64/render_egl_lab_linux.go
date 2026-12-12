//go:build linux && cgo && apkc_egl_lab

package nativearm64

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>
#include <stdint.h>
// Optional independent host lab adapter. The emulator's browser build does not
// link EGL, Mesa or any native graphics runtime.
typedef void *EGLHandle;
typedef unsigned int EGLBool;
typedef struct {
 void *lib;
 EGLHandle display,context,surface;
 EGLBool (*makeCurrent)(EGLHandle,EGLHandle,EGLHandle,EGLHandle);
 EGLBool (*destroyContext)(EGLHandle,EGLHandle);
 EGLBool (*destroySurface)(EGLHandle,EGLHandle);
 EGLBool (*terminate)(EGLHandle);
 void (*clearColor)(float,float,float,float);
 void (*clear)(unsigned int);
 void (*scissor)(int,int,int,int);
 void (*viewport)(int,int,int,int);
 void (*enable)(unsigned int);
 void (*disable)(unsigned int);
 void (*readPixels)(int,int,int,int,unsigned int,unsigned int,void*);
 unsigned int (*getError)(void);
 const unsigned char *(*getString)(unsigned int);
 void (*getIntegerv)(unsigned int,int*);
} LabEGL;
static void lab_close(LabEGL *g) {
 if(!g)return;
 if(g->display){if(g->makeCurrent)g->makeCurrent(g->display,0,0,0);if(g->surface&&g->destroySurface)g->destroySurface(g->display,g->surface);if(g->context&&g->destroyContext)g->destroyContext(g->display,g->context);if(g->terminate)g->terminate(g->display);}
 if(g->lib)dlclose(g->lib);free(g);
}
static LabEGL *lab_open(int w,int h) {
 LabEGL *g=calloc(1,sizeof(*g));if(!g)return 0;
 g->lib=dlopen("libEGL.so.1",RTLD_NOW|RTLD_LOCAL);if(!g->lib)goto fail;
 void *(*proc)(const char*)=dlsym(g->lib,"eglGetProcAddress");if(!proc)goto fail;
 EGLHandle (*getPlatform)(unsigned int,void*,const int*)=proc("eglGetPlatformDisplayEXT");
 EGLBool (*initialize)(EGLHandle,int*,int*)=dlsym(g->lib,"eglInitialize");
 EGLBool (*bindAPI)(unsigned int)=dlsym(g->lib,"eglBindAPI");
 EGLBool (*choose)(EGLHandle,const int*,EGLHandle*,int,int*)=dlsym(g->lib,"eglChooseConfig");
 EGLHandle (*createContext)(EGLHandle,EGLHandle,EGLHandle,const int*)=dlsym(g->lib,"eglCreateContext");
 EGLHandle (*createSurface)(EGLHandle,EGLHandle,const int*)=dlsym(g->lib,"eglCreatePbufferSurface");
 g->makeCurrent=dlsym(g->lib,"eglMakeCurrent");g->destroyContext=dlsym(g->lib,"eglDestroyContext");g->destroySurface=dlsym(g->lib,"eglDestroySurface");g->terminate=dlsym(g->lib,"eglTerminate");
 if(!getPlatform||!initialize||!bindAPI||!choose||!createContext||!createSurface||!g->makeCurrent||!g->destroyContext||!g->destroySurface||!g->terminate)goto fail;
 g->display=getPlatform(0x31DD,0,0);if(!g->display||!initialize(g->display,0,0)||!bindAPI(0x30A0))goto fail;
 int attrs[]={0x3033,1,0x3040,0x40,0x3024,8,0x3023,8,0x3022,8,0x3021,8,0x3038};
 EGLHandle config=0;int n=0;if(!choose(g->display,attrs,&config,1,&n)||n<1)goto fail;
 int ctx[]={0x3098,3,0x3038};g->context=createContext(g->display,config,0,ctx);if(!g->context)goto fail;
 int size[]={0x3057,w,0x3056,h,0x3038};g->surface=createSurface(g->display,config,size);if(!g->surface||!g->makeCurrent(g->display,g->surface,g->surface,g->context))goto fail;
 g->clearColor=proc("glClearColor");g->clear=proc("glClear");g->scissor=proc("glScissor");g->viewport=proc("glViewport");g->enable=proc("glEnable");g->disable=proc("glDisable");g->readPixels=proc("glReadPixels");g->getError=proc("glGetError");g->getString=proc("glGetString");g->getIntegerv=proc("glGetIntegerv");
 if(!g->clearColor||!g->clear||!g->scissor||!g->viewport||!g->enable||!g->disable||!g->readPixels||!g->getError||!g->getString||!g->getIntegerv)goto fail;
 return g;
 fail:lab_close(g);return 0;
}
static unsigned lab_clear_color(LabEGL*g,float r,float b,float c,float a){g->clearColor(r,b,c,a);return g->getError();}
static unsigned lab_clear(LabEGL*g,unsigned m){g->clear(m);return g->getError();}
static unsigned lab_scissor(LabEGL*g,int x,int y,int w,int h){g->scissor(x,y,w,h);return g->getError();}
static unsigned lab_viewport(LabEGL*g,int x,int y,int w,int h){g->viewport(x,y,w,h);return g->getError();}
static unsigned lab_enable(LabEGL*g,unsigned cap,int enabled){if(enabled)g->enable(cap);else g->disable(cap);return g->getError();}
static unsigned lab_read(LabEGL*g,int w,int h,void*p){g->readPixels(0,0,w,h,0x1908,0x1401,p);return g->getError();}
static const char* lab_get_string(LabEGL*g,unsigned p){return (const char*)g->getString(p);}
static unsigned lab_get_int(LabEGL*g,unsigned p,int*v){g->getIntegerv(p,v);return g->getError();}
*/
import "C"
import (
	"fmt"
	"runtime"
	"unsafe"
)

type labEGLBackend struct {
	g    *C.LabEGL
	w, h int
}

// NewLabEGLBackend is available only under the explicit apkc_egl_lab build tag.
// The creator must call all methods and Close on the same goroutine.
func NewLabEGLBackend(w, h int) (RenderBackend, error) {
	if !validRenderSize(w, h) {
		return nil, fmt.Errorf("invalid EGL dimensions")
	}
	runtime.LockOSThread()
	g := C.lab_open(C.int(w), C.int(h))
	if g == nil {
		runtime.UnlockOSThread()
		return nil, fmt.Errorf("real EGL ES3 pbuffer unavailable")
	}
	return &labEGLBackend{g, w, h}, nil
}
func labError(e C.uint) error {
	if e != 0 {
		return fmt.Errorf("EGL lab GLES error %#x", e)
	}
	return nil
}
func (b *labEGLBackend) ClearColor(r, g, bl, a float32) error {
	return labError(C.lab_clear_color(b.g, C.float(r), C.float(g), C.float(bl), C.float(a)))
}
func (b *labEGLBackend) Clear(m uint32) error { return labError(C.lab_clear(b.g, C.uint(m))) }
func (b *labEGLBackend) Scissor(x, y, w, h int32) error {
	return labError(C.lab_scissor(b.g, C.int(x), C.int(y), C.int(w), C.int(h)))
}
func (b *labEGLBackend) Viewport(x, y, w, h int32) error {
	return labError(C.lab_viewport(b.g, C.int(x), C.int(y), C.int(w), C.int(h)))
}
func (b *labEGLBackend) Enable(c uint32, e bool) error {
	v := 0
	if e {
		v = 1
	}
	return labError(C.lab_enable(b.g, C.uint(c), C.int(v)))
}
func (b *labEGLBackend) ReadRGBA(w, h int) ([]byte, error) {
	if w != b.w || h != b.h {
		return nil, fmt.Errorf("EGL dimensions mismatch")
	}
	p := make([]byte, w*h*4)
	if e := labError(C.lab_read(b.g, C.int(w), C.int(h), unsafe.Pointer(&p[0]))); e != nil {
		return nil, e
	}
	return p, nil
}
func (b *labEGLBackend) Close() error {
	if b.g != nil {
		C.lab_close(b.g)
		b.g = nil
		runtime.UnlockOSThread()
	}
	return nil
}

func (b *labEGLBackend) QueryString(p uint32) (string, error) {
	v := C.lab_get_string(b.g, C.uint(p))
	if v == nil {
		return "", fmt.Errorf("GL string %#x unavailable", p)
	}
	return C.GoString(v), nil
}
func (b *labEGLBackend) QueryInteger(p uint32) (int32, error) {
	var v C.int
	e := labError(C.lab_get_int(b.g, C.uint(p), &v))
	return int32(v), e
}
