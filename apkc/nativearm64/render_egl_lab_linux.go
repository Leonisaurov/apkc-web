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
 void *(*proc)(const char*);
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
 void *(*proc)(const char*)=dlsym(g->lib,"eglGetProcAddress");if(!proc)goto fail;g->proc=proc;
 EGLHandle (*getPlatform)(unsigned int,void*,const int*)=proc("eglGetPlatformDisplayEXT");
 EGLBool (*initialize)(EGLHandle,int*,int*)=dlsym(g->lib,"eglInitialize");
 EGLBool (*bindAPI)(unsigned int)=dlsym(g->lib,"eglBindAPI");
 EGLBool (*choose)(EGLHandle,const int*,EGLHandle*,int,int*)=dlsym(g->lib,"eglChooseConfig");
 EGLHandle (*createContext)(EGLHandle,EGLHandle,EGLHandle,const int*)=dlsym(g->lib,"eglCreateContext");
 EGLHandle (*createSurface)(EGLHandle,EGLHandle,const int*)=dlsym(g->lib,"eglCreatePbufferSurface");
 g->makeCurrent=dlsym(g->lib,"eglMakeCurrent");g->destroyContext=dlsym(g->lib,"eglDestroyContext");g->destroySurface=dlsym(g->lib,"eglDestroySurface");g->terminate=dlsym(g->lib,"eglTerminate");
 if(!getPlatform||!initialize||!bindAPI||!choose||!createContext||!createSurface||!g->makeCurrent||!g->destroyContext||!g->destroySurface||!g->terminate)goto fail;
 g->display=getPlatform(0x31DD,0,0);if(!g->display||!initialize(g->display,0,0)||!bindAPI(0x30A0))goto fail;
 int attrs[]={0x3033,1,0x3040,0x40,0x3024,8,0x3023,8,0x3022,8,0x3021,8,0x3025,16,0x3026,8,0x3038};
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
static unsigned lab_read(LabEGL*g,int x,int y,int w,int h,void*p){g->readPixels(x,y,w,h,0x1908,0x1401,p);return g->getError();}
static unsigned lab_get_float(LabEGL*g,unsigned p,float*v){void(*f)(unsigned,float*)=g->proc("glGetFloatv");if(!f)return 0x0502;f(p,v);return g->getError();}
static const char* lab_get_string(LabEGL*g,unsigned p){return (const char*)g->getString(p);}
static unsigned lab_get_int(LabEGL*g,unsigned p,int*v){g->getIntegerv(p,v);return g->getError();}
// Resolve the real function in the current GLES context and use its exact
// prototype, including GLboolean and GLfloat parameters.
static unsigned lab_raster(LabEGL*g,const char*name,unsigned op,unsigned a,unsigned b,unsigned c,unsigned d,float x,float y,float z,float w){
 void *p=g->proc(name);if(!p)return 0x0502;
 switch(op){
 case 0:((void(*)(unsigned))p)(a);break;
 case 1:((void(*)(unsigned,unsigned))p)(a,b);break;
 case 2:((void(*)(unsigned,unsigned,unsigned,unsigned))p)(a,b,c,d);break;
 case 3:((void(*)(float,float,float,float))p)(x,y,z,w);break;
 case 4:((void(*)(float))p)(x);break;
 case 5:((void(*)(int))p)((int)a);break;
 case 6:((void(*)(unsigned char,unsigned char,unsigned char,unsigned char))p)((unsigned char)a,(unsigned char)b,(unsigned char)c,(unsigned char)d);break;
 case 7:((void(*)(unsigned char))p)((unsigned char)a);break;
 case 8:((void(*)(unsigned,int,unsigned))p)(a,(int)b,c);break;
 case 9:((void(*)(unsigned,unsigned,unsigned))p)(a,b,c);break;
 case 10:((void(*)(unsigned,unsigned,float))p)(a,b,x);break;
 default:return 0x0500;
 }
 return g->getError();
}
static unsigned lab_clear_float_buffer(LabEGL*g,unsigned buffer,int drawbuffer,float *values){void(*f)(unsigned,int,const float*)=g->proc("glClearBufferfv");if(!f)return 0x0502;f(buffer,drawbuffer,values);return g->getError();}
static unsigned lab_get_int64(LabEGL*g,unsigned p,int64_t*v){void(*f)(unsigned,int64_t*)=g->proc("glGetInteger64v");if(!f)return 0x0502;f(p,v);return g->getError();}
// Programmable pipeline uses the real context's GLES entry points. No fake
// compiler status, geometry or framebuffer contents are generated by this adapter.
static unsigned lab_create_shader(LabEGL*g,unsigned kind,unsigned *out){unsigned (*f)(unsigned)=g->proc("glCreateShader");if(!f)return 0x0502;*out=f(kind);return g->getError();}
static unsigned lab_create_program(LabEGL*g,unsigned *out){unsigned (*f)(void)=g->proc("glCreateProgram");if(!f)return 0x0502;*out=f();return g->getError();}
static unsigned lab_shader_source(LabEGL*g,unsigned id,const char *source,int n){void (*f)(unsigned,int,const char*const*,const int*)=g->proc("glShaderSource");if(!f)return 0x0502;f(id,1,&source,&n);return g->getError();}
static unsigned lab_one(LabEGL*g,const char*name,unsigned id){void (*f)(unsigned)=g->proc(name);if(!f)return 0x0502;f(id);return g->getError();}
static unsigned lab_two(LabEGL*g,const char*name,unsigned a,unsigned b){void (*f)(unsigned,unsigned)=g->proc(name);if(!f)return 0x0502;f(a,b);return g->getError();}
static unsigned lab_object_param(LabEGL*g,int shader,unsigned id,unsigned p,int *out){void (*f)(unsigned,unsigned,int*)=g->proc(shader?"glGetShaderiv":"glGetProgramiv");if(!f)return 0x0502;f(id,p,out);return g->getError();}
static unsigned lab_object_log(LabEGL*g,int shader,unsigned id,int size,int *n,char *out){void (*f)(unsigned,int,int*,char*)=g->proc(shader?"glGetShaderInfoLog":"glGetProgramInfoLog");if(!f)return 0x0502;f(id,size,n,out);return g->getError();}
static unsigned lab_gen_buffer(LabEGL*g,unsigned *id){void (*f)(int,unsigned*)=g->proc("glGenBuffers");if(!f)return 0x0502;f(1,id);return g->getError();}
static unsigned lab_delete_buffer(LabEGL*g,unsigned id){void (*f)(int,const unsigned*)=g->proc("glDeleteBuffers");if(!f)return 0x0502;f(1,&id);return g->getError();}
static unsigned lab_buffer_data(LabEGL*g,unsigned target,intptr_t size,const void *data,unsigned usage){void (*f)(unsigned,intptr_t,const void*,unsigned)=g->proc("glBufferData");if(!f)return 0x0502;f(target,size,data,usage);return g->getError();}
static unsigned lab_vertex_attrib_4f(LabEGL*g,unsigned index,float x,float y,float z,float w){void(*f)(unsigned,float,float,float,float)=g->proc("glVertexAttrib4f");if(!f)return 0x0502;f(index,x,y,z,w);return g->getError();}
static unsigned lab_vertex_attrib_i4ui(LabEGL*g,unsigned index,unsigned x,unsigned y,unsigned z,unsigned w){void(*f)(unsigned,unsigned,unsigned,unsigned,unsigned)=g->proc("glVertexAttribI4ui");if(!f)return 0x0502;f(index,x,y,z,w);return g->getError();}
static unsigned lab_vertex_attrib_i(LabEGL*g,unsigned i,int size,unsigned kind,int stride,unsigned offset){int buffer=0;g->getIntegerv(0x8894,&buffer);if(!buffer)return 0x0502;void(*f)(unsigned,int,unsigned,int,const void*)=g->proc("glVertexAttribIPointer");if(!f)return 0x0502;f(i,size,kind,stride,(const void*)(uintptr_t)offset);return g->getError();}
static unsigned lab_vertex_attrib(LabEGL*g,unsigned i,int size,unsigned kind,unsigned char normalized,int stride,unsigned offset){int buffer=0;g->getIntegerv(0x8894,&buffer);if(!buffer)return 0x0502;void (*f)(unsigned,int,unsigned,unsigned char,int,const void*)=g->proc("glVertexAttribPointer");if(!f)return 0x0502;f(i,size,kind,normalized,stride,(const void*)(uintptr_t)offset);return g->getError();}
static unsigned lab_draw_arrays(LabEGL*g,unsigned mode,int first,int count){void (*f)(unsigned,int,int)=g->proc("glDrawArrays");if(!f)return 0x0502;f(mode,first,count);return g->getError();}
static unsigned lab_gen_vao(LabEGL*g,unsigned *id){void(*f)(int,unsigned*)=g->proc("glGenVertexArrays");if(!f)return 0x0502;f(1,id);return g->getError();}
static unsigned lab_del_vao(LabEGL*g,unsigned id){void(*f)(int,const unsigned*)=g->proc("glDeleteVertexArrays");if(!f)return 0x0502;f(1,&id);return g->getError();}
static unsigned lab_bind_buffer_base(LabEGL*g,unsigned target,unsigned index,unsigned buffer){void(*f)(unsigned,unsigned,unsigned)=g->proc("glBindBufferBase");if(!f)return 0x0502;f(target,index,buffer);return g->getError();}
static unsigned lab_indexed_buffer_size(LabEGL*g,unsigned target,unsigned buffer,int*out){
 unsigned pname=target==0x8a11?0x8a28:0x8c8f;int old=0;
 void(*bind)(unsigned,unsigned)=g->proc("glBindBuffer");void(*get)(unsigned,unsigned,int*)=g->proc("glGetBufferParameteriv");unsigned char(*is)(unsigned)=g->proc("glIsBuffer");
 if(!bind||!get||!is||!is(buffer))return 0x0502;
 g->getIntegerv(pname,&old);unsigned e=g->getError();if(e)return e;
 bind(target,buffer);e=g->getError();if(e)return e;
 get(target,0x8764,out);e=g->getError();bind(target,(unsigned)old);unsigned restore=g->getError();return e?e:restore;
}
static unsigned lab_bind_buffer_range(LabEGL*g,unsigned target,unsigned index,unsigned buffer,intptr_t offset,intptr_t size){void(*f)(unsigned,unsigned,unsigned,intptr_t,intptr_t)=g->proc("glBindBufferRange");if(!f)return 0x0502;f(target,index,buffer,offset,size);return g->getError();}
static unsigned lab_bound_buffer_size(LabEGL*g,unsigned target,int*out){void(*f)(unsigned,unsigned,int*)=g->proc("glGetBufferParameteriv");if(!f)return 0x0502;f(target,0x8764,out);return g->getError();}
static unsigned lab_read_bound_buffer(LabEGL*g,unsigned target,intptr_t off,intptr_t n,void*out){
 void*(*map)(unsigned,intptr_t,intptr_t,unsigned)=g->proc("glMapBufferRange");unsigned char(*unmap)(unsigned)=g->proc("glUnmapBuffer");if(!map||!unmap)return 0x0502;
 void*p=map(target,off,n,1);unsigned e=g->getError();if(!p)return e?e:0x0502;
 if(!e){unsigned char*dst=out,*src=p;for(intptr_t i=0;i<n;i++)dst[i]=src[i];}
 unsigned char ok=unmap(target);unsigned ue=g->getError();return e?e:ue?ue:ok?0:0x0502;
}
static unsigned lab_buffer_sub(LabEGL*g,unsigned t,intptr_t off,intptr_t n,const void *p){void(*f)(unsigned,intptr_t,intptr_t,const void*)=g->proc("glBufferSubData");if(!f)return 0x0502;f(t,off,n,p);return g->getError();}
static unsigned lab_draw_elements(LabEGL*g,unsigned m,int n,unsigned k,unsigned off){int ebo=0;g->getIntegerv(0x8895,&ebo);if(!ebo)return 0x0502;void(*f)(unsigned,int,unsigned,const void*)=g->proc("glDrawElements");if(!f)return 0x0502;f(m,n,k,(const void*)(uintptr_t)off);return g->getError();}
static unsigned lab_draw_arrays_inst(LabEGL*g,unsigned m,int f0,int n,int i){void(*f)(unsigned,int,int,int)=g->proc("glDrawArraysInstanced");if(!f)return 0x0502;f(m,f0,n,i);return g->getError();}
static unsigned lab_draw_elements_inst(LabEGL*g,unsigned m,int n,unsigned k,unsigned off,int i){int ebo=0;g->getIntegerv(0x8895,&ebo);if(!ebo)return 0x0502;void(*f)(unsigned,int,unsigned,const void*,int)=g->proc("glDrawElementsInstanced");if(!f)return 0x0502;f(m,n,k,(const void*)(uintptr_t)off,i);return g->getError();}
static unsigned lab_gen_texture(LabEGL*g,unsigned*id){void(*f)(int,unsigned*)=g->proc("glGenTextures");if(!f)return 0x0502;f(1,id);return g->getError();}
static unsigned lab_del_texture(LabEGL*g,unsigned id){void(*f)(int,const unsigned*)=g->proc("glDeleteTextures");if(!f)return 0x0502;f(1,&id);return g->getError();}
static unsigned lab_uniform_loc(LabEGL*g,unsigned program,const char*name,int*out){int(*f)(unsigned,const char*)=g->proc("glGetUniformLocation");if(!f)return 0x0502;*out=f(program,name);return g->getError();}
static unsigned lab_uniform_block_index(LabEGL*g,unsigned program,const char*name,unsigned*out){unsigned(*f)(unsigned,const char*)=g->proc("glGetUniformBlockIndex");if(!f)return 0x0502;*out=f(program,name);return g->getError();}
static unsigned lab_uniform_block_binding(LabEGL*g,unsigned program,unsigned index,unsigned binding){void(*f)(unsigned,unsigned,unsigned)=g->proc("glUniformBlockBinding");if(!f)return 0x0502;f(program,index,binding);return g->getError();}
static unsigned lab_uniform(LabEGL*g,const char*name,int loc,int count,int kind,int matrix,const void*data){
 void*p=g->proc(name);if(!p)return 0x0502;
 if(matrix){void(*f)(int,int,unsigned char,const float*)=p;f(loc,count,0,data);}
 else if(kind=='f'){void(*f)(int,int,const float*)=p;f(loc,count,data);}
 else if(kind=='i'){void(*f)(int,int,const int*)=p;f(loc,count,data);}
 else {void(*f)(int,int,const unsigned*)=p;f(loc,count,data);}
 return g->getError();
}
static unsigned lab_fence_sync(LabEGL*g,unsigned condition,unsigned flags,void**out){void*(*f)(unsigned,unsigned)=g->proc("glFenceSync");if(!f)return 0x0502;*out=f(condition,flags);return g->getError();}
static unsigned lab_delete_sync(LabEGL*g,void*sync){void(*f)(void*)=g->proc("glDeleteSync");if(!f)return 0x0502;f(sync);return g->getError();}
static unsigned lab_client_wait_sync(LabEGL*g,void*sync,unsigned flags,uint64_t timeout,unsigned*out){unsigned(*f)(void*,unsigned,uint64_t)=g->proc("glClientWaitSync");if(!f)return 0x0502;*out=f(sync,flags,timeout);return g->getError();}
static unsigned lab_sync_parameter(LabEGL*g,void*sync,unsigned pname,int*out){void(*f)(void*,unsigned,int,int*,int*)=g->proc("glGetSynciv");if(!f)return 0x0502;int n=0;f(sync,pname,1,&n,out);unsigned e=g->getError();return e?e:(n==1?0:0x0502);}
static unsigned lab_flush(LabEGL*g){void(*f)(void)=g->proc("glFlush");if(!f)return 0x0502;f();return g->getError();}
static unsigned lab_finish(LabEGL*g){void(*f)(void)=g->proc("glFinish");if(!f)return 0x0502;f();return g->getError();}
static unsigned lab_gen_query(LabEGL*g,unsigned*id){void(*f)(int,unsigned*)=g->proc("glGenQueries");if(!f)return 0x0502;f(1,id);return g->getError();}
static unsigned lab_del_query(LabEGL*g,unsigned id){void(*f)(int,const unsigned*)=g->proc("glDeleteQueries");if(!f)return 0x0502;f(1,&id);return g->getError();}
static unsigned lab_gen_rb(LabEGL*g,unsigned*id){void(*f)(int,unsigned*)=g->proc("glGenRenderbuffers");if(!f)return 0x0502;f(1,id);return g->getError();}
static unsigned lab_del_rb(LabEGL*g,unsigned id){void(*f)(int,const unsigned*)=g->proc("glDeleteRenderbuffers");if(!f)return 0x0502;f(1,&id);return g->getError();}
static unsigned lab_rb_storage(LabEGL*g,unsigned t,unsigned fmt,int w,int h,int samples,int ms){if(ms){void(*f)(unsigned,int,unsigned,int,int)=g->proc("glRenderbufferStorageMultisample");if(!f)return 0x0502;f(t,samples,fmt,w,h);}else{void(*f)(unsigned,unsigned,int,int)=g->proc("glRenderbufferStorage");if(!f)return 0x0502;f(t,fmt,w,h);}return g->getError();}
static unsigned lab_fbo_rb(LabEGL*g,unsigned t,unsigned a,unsigned rt,unsigned id){void(*f)(unsigned,unsigned,unsigned,unsigned)=g->proc("glFramebufferRenderbuffer");if(!f)return 0x0502;f(t,a,rt,id);return g->getError();}
static unsigned lab_fbo_layer(LabEGL*g,unsigned t,unsigned a,unsigned id,int level,int layer){void(*f)(unsigned,unsigned,unsigned,int,int)=g->proc("glFramebufferTextureLayer");if(!f)return 0x0502;f(t,a,id,level,layer);return g->getError();}
static unsigned lab_draw_buffers(LabEGL*g,int n,const unsigned*ids){void(*f)(int,const unsigned*)=g->proc("glDrawBuffers");if(!f)return 0x0502;f(n,ids);return g->getError();}
static unsigned lab_gen_fbo(LabEGL*g,unsigned*id){void(*f)(int,unsigned*)=g->proc("glGenFramebuffers");if(!f)return 0x0502;f(1,id);return g->getError();}
static unsigned lab_del_fbo(LabEGL*g,unsigned id){void(*f)(int,const unsigned*)=g->proc("glDeleteFramebuffers");if(!f)return 0x0502;f(1,&id);return g->getError();}
static unsigned lab_tex_param(LabEGL*g,unsigned t,unsigned p,int v){void(*f)(unsigned,unsigned,int)=g->proc("glTexParameteri");if(!f)return 0x0502;f(t,p,v);return g->getError();}
static unsigned lab_tex_image2(LabEGL*g,unsigned t,int l,int internal,int w,int h,unsigned fmt,unsigned k,const void*p){void(*f)(unsigned,int,int,int,int,int,unsigned,unsigned,const void*)=g->proc("glTexImage2D");if(!f)return 0x0502;f(t,l,internal,w,h,0,fmt,k,p);return g->getError();}
static unsigned lab_tex_sub2(LabEGL*g,unsigned t,int l,int x,int y,int w,int h,unsigned fmt,unsigned k,const void*p){void(*f)(unsigned,int,int,int,int,int,unsigned,unsigned,const void*)=g->proc("glTexSubImage2D");if(!f)return 0x0502;f(t,l,x,y,w,h,fmt,k,p);return g->getError();}
static unsigned lab_tex_image3(LabEGL*g,unsigned t,int l,int internal,int w,int h,int d,unsigned fmt,unsigned k,const void*p){void(*f)(unsigned,int,int,int,int,int,int,unsigned,unsigned,const void*)=g->proc("glTexImage3D");if(!f)return 0x0502;f(t,l,internal,w,h,d,0,fmt,k,p);return g->getError();}
static unsigned lab_tex_sub3(LabEGL*g,unsigned t,int l,int x,int y,int z,int w,int h,int d,unsigned fmt,unsigned k,const void*p){void(*f)(unsigned,int,int,int,int,int,int,int,unsigned,unsigned,const void*)=g->proc("glTexSubImage3D");if(!f)return 0x0502;f(t,l,x,y,z,w,h,d,fmt,k,p);return g->getError();}
static unsigned lab_tex_storage(LabEGL*g,unsigned t,int l,unsigned internal,int w,int h){void(*f)(unsigned,int,unsigned,int,int)=g->proc("glTexStorage2D");if(!f)return 0x0502;f(t,l,internal,w,h);return g->getError();}
static unsigned lab_fbo_attach(LabEGL*g,unsigned t,unsigned a,unsigned tt,unsigned id,int l){void(*f)(unsigned,unsigned,unsigned,unsigned,int)=g->proc("glFramebufferTexture2D");if(!f)return 0x0502;f(t,a,tt,id,l);return g->getError();}
static unsigned lab_fbo_status(LabEGL*g,unsigned t,unsigned*out){unsigned(*f)(unsigned)=g->proc("glCheckFramebufferStatus");if(!f)return 0x0502;*out=f(t);return g->getError();}
static unsigned lab_blit(LabEGL*g,int x0,int y0,int x1,int y1,int a0,int b0,int a1,int b1,unsigned m,unsigned filter){void(*f)(int,int,int,int,int,int,int,int,unsigned,unsigned)=g->proc("glBlitFramebuffer");if(!f)return 0x0502;f(x0,y0,x1,y1,a0,b0,a1,b1,m,filter);return g->getError();}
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
	syncs map[uint32]unsafe.Pointer
	nextSync uint32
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
	return &labEGLBackend{g:g, w:w, h:h}, nil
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
func (b *labEGLBackend) ReadRGBA(w, h int) (pixels []byte, err error) {
	if w != b.w || h != b.h {
		return nil, fmt.Errorf("EGL dimensions mismatch")
	}
	return b.ReadPixelsRGBA(0, 0, w, h)
}
func (b *labEGLBackend) ReadPixelsRGBA(x, y, w, h int) (pixels []byte, err error) {
	if !validRenderSize(w,h) { return nil, fmt.Errorf("EGL readback size") }
	for _, pname := range []uint32{0x0d02, 0x0d03, 0x0d04} {
		v,e := b.QueryInteger(pname); if e != nil { return nil,e }; if v!=0 { return nil,fmt.Errorf("nondefault pack layout unsupported") }
	}
	pack, e := b.QueryInteger(0x88ed)
	if e != nil { return nil, e }; if pack != 0 { return nil, fmt.Errorf("readback with pixel pack buffer unsupported") }
	alignment, e := b.QueryInteger(0x0d05)
	if e != nil { return nil, e }
	if e = b.PixelStore(0x0d05, 1); e != nil { return nil, e }
	defer func(){ if e := b.PixelStore(0x0d05, alignment); e != nil && err == nil { pixels = nil; err = e } }()
	p := make([]byte, w*h*4)
	if e := labError(C.lab_read(b.g, C.int(x), C.int(y), C.int(w), C.int(h), unsafe.Pointer(&p[0]))); e != nil {
		return nil, e
	}
	return p, nil
}
func (b *labEGLBackend) QueryFloat(p uint32) ([]float32, error) {
	n := renderFloatArity(p)
	if n == 0 { return nil, fmt.Errorf("unsupported float query %#x", p) }
	var v [4]C.float
	if e := labError(C.lab_get_float(b.g, C.uint(p), &v[0])); e != nil { return nil, e }
	out := make([]float32,n)
	for i := range out { out[i]=float32(v[i]) }
	return out,nil
}
func (b *labEGLBackend) Close() error {
	if b.g != nil {
		C.lab_close(b.g)
		b.syncs=nil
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

func (b *labEGLBackend) CreateShader(k uint32) (uint32, error) {
	var id C.uint
	e := labError(C.lab_create_shader(b.g, C.uint(k), &id))
	return uint32(id), e
}
func (b *labEGLBackend) ShaderSource(id uint32, s string) error {
	p := C.CString(s)
	defer C.free(unsafe.Pointer(p))
	return labError(C.lab_shader_source(b.g, C.uint(id), p, C.int(len(s))))
}
func (b *labEGLBackend) one(name string, id uint32) error {
	p := C.CString(name)
	defer C.free(unsafe.Pointer(p))
	return labError(C.lab_one(b.g, p, C.uint(id)))
}
func (b *labEGLBackend) two(name string, a, c uint32) error {
	p := C.CString(name)
	defer C.free(unsafe.Pointer(p))
	return labError(C.lab_two(b.g, p, C.uint(a), C.uint(c)))
}
func (b *labEGLBackend) CompileShader(id uint32) error { return b.one("glCompileShader", id) }
func (b *labEGLBackend) objectParameter(shader C.int, id, p uint32) (int32, error) {
	var value C.int
	e := labError(C.lab_object_param(b.g, shader, C.uint(id), C.uint(p), &value))
	return int32(value), e
}
func (b *labEGLBackend) objectLog(shader C.int, id uint32) (string, error) {
	n, e := b.objectParameter(shader, id, 0x8b84)
	if e != nil {
		return "", e
	}
	if n <= 0 {
		return "", nil
	}
	if n > maxShaderSource {
		return "", fmt.Errorf("driver log too long")
	}
	p := make([]byte, n)
	var length C.int
	e = labError(C.lab_object_log(b.g, shader, C.uint(id), C.int(n), &length, (*C.char)(unsafe.Pointer(&p[0]))))
	if e != nil {
		return "", e
	}
	if length < 0 || int(length) > len(p) {
		return "", fmt.Errorf("invalid log length")
	}
	return string(p[:int(length)]), nil
}
func (b *labEGLBackend) ShaderParameter(id, p uint32) (int32, error) {
	return b.objectParameter(1, id, p)
}
func (b *labEGLBackend) ShaderLog(id uint32) (string, error) { return b.objectLog(1, id) }
func (b *labEGLBackend) DeleteShader(id uint32) error        { return b.one("glDeleteShader", id) }
func (b *labEGLBackend) CreateProgram() (uint32, error) {
	var id C.uint
	e := labError(C.lab_create_program(b.g, &id))
	return uint32(id), e
}
func (b *labEGLBackend) AttachShader(p, s uint32) error { return b.two("glAttachShader", p, s) }
func (b *labEGLBackend) LinkProgram(id uint32) error    { return b.one("glLinkProgram", id) }
func (b *labEGLBackend) ProgramParameter(id, p uint32) (int32, error) {
	return b.objectParameter(0, id, p)
}
func (b *labEGLBackend) ProgramLog(id uint32) (string, error) { return b.objectLog(0, id) }
func (b *labEGLBackend) UseProgram(id uint32) error           { return b.one("glUseProgram", id) }
func (b *labEGLBackend) DeleteProgram(id uint32) error        { return b.one("glDeleteProgram", id) }
func (b *labEGLBackend) CreateBuffer() (uint32, error) {
	var id C.uint
	e := labError(C.lab_gen_buffer(b.g, &id))
	return uint32(id), e
}
func (b *labEGLBackend) BindBuffer(t, id uint32) error { return b.two("glBindBuffer", t, id) }
func (b *labEGLBackend) BufferData(t uint32, size int, data []byte, usage uint32) error {
	var p unsafe.Pointer
	if len(data) > 0 {
		p = unsafe.Pointer(&data[0])
	}
	return labError(C.lab_buffer_data(b.g, C.uint(t), C.intptr_t(size), p, C.uint(usage)))
}
func (b *labEGLBackend) DeleteBuffer(id uint32) error {
	return labError(C.lab_delete_buffer(b.g, C.uint(id)))
}
func (b *labEGLBackend) EnableVertexAttrib(i uint32, e bool) error {
	if e {
		return b.one("glEnableVertexAttribArray", i)
	}
	return b.one("glDisableVertexAttribArray", i)
}
func (b *labEGLBackend) VertexAttribPointer(i uint32, n int32, k uint32, normalized bool, stride int32, offset uint32) error {
	bound, e := b.QueryInteger(0x8894)
	if e != nil {
		return e
	}
	if bound == 0 {
		return fmt.Errorf("client-side vertex arrays are not supported by the bridge")
	}
	var norm C.uchar
	if normalized {
		norm = 1
	}
	return labError(C.lab_vertex_attrib(b.g, C.uint(i), C.int(n), C.uint(k), norm, C.int(stride), C.uint(offset)))
}
func (b *labEGLBackend) DrawArrays(m uint32, f, n int32) error {
	return labError(C.lab_draw_arrays(b.g, C.uint(m), C.int(f), C.int(n)))
}

func(b *labEGLBackend) QueryIntegerPair(p uint32)([2]int32,error){
    var v [2]C.int
    e:=labError(C.lab_get_int(b.g,C.uint(p),&v[0]))
    return [2]int32{int32(v[0]),int32(v[1])},e
}
func(b *labEGLBackend) QueryInteger64(p uint32)(int64,error){
    var v C.int64_t
    e:=labError(C.lab_get_int64(b.g,C.uint(p),&v))
    return int64(v),e
}

func(b *labEGLBackend) CreateVertexArray()(uint32,error){var id C.uint;e:=labError(C.lab_gen_vao(b.g,&id));return uint32(id),e}
func(b *labEGLBackend) BindVertexArray(id uint32)error{return b.one("glBindVertexArray",id)}
func(b *labEGLBackend) DeleteVertexArray(id uint32)error{return labError(C.lab_del_vao(b.g,C.uint(id)))}
func(b *labEGLBackend) BufferSubData(t uint32,off int,data []byte)error{
    var p unsafe.Pointer;if len(data)>0{p=unsafe.Pointer(&data[0])}
    return labError(C.lab_buffer_sub(b.g,C.uint(t),C.intptr_t(off),C.intptr_t(len(data)),p))
}
func(b *labEGLBackend) VertexAttribDivisor(i,d uint32)error{return b.two("glVertexAttribDivisor",i,d)}
func(b *labEGLBackend) DrawElements(m uint32,n int32,k,o uint32)error{return labError(C.lab_draw_elements(b.g,C.uint(m),C.int(n),C.uint(k),C.uint(o)))}
func(b *labEGLBackend) DrawArraysInstanced(m uint32,f,n,i int32)error{return labError(C.lab_draw_arrays_inst(b.g,C.uint(m),C.int(f),C.int(n),C.int(i)))}
func(b *labEGLBackend) DrawElementsInstanced(m uint32,n int32,k,o uint32,i int32)error{return labError(C.lab_draw_elements_inst(b.g,C.uint(m),C.int(n),C.uint(k),C.uint(o),C.int(i)))}

func(b *labEGLBackend) CreateTexture()(uint32,error){var id C.uint;e:=labError(C.lab_gen_texture(b.g,&id));return uint32(id),e}
func(b *labEGLBackend) DeleteTexture(id uint32)error{return labError(C.lab_del_texture(b.g,C.uint(id)))}
func(b *labEGLBackend) BindTexture(t,id uint32)error{return b.two("glBindTexture",t,id)}
func(b *labEGLBackend) TexParameteri(t,p uint32,v int32)error{return labError(C.lab_tex_param(b.g,C.uint(t),C.uint(p),C.int(v)))}
func(b *labEGLBackend) TexStorage2D(t uint32,l,internal,w,h int32)error{return labError(C.lab_tex_storage(b.g,C.uint(t),C.int(l),C.uint(internal),C.int(w),C.int(h)))}
func(b *labEGLBackend) CreateFramebuffer()(uint32,error){var id C.uint;e:=labError(C.lab_gen_fbo(b.g,&id));return uint32(id),e}
func(b *labEGLBackend) DeleteFramebuffer(id uint32)error{return labError(C.lab_del_fbo(b.g,C.uint(id)))}
func(b *labEGLBackend) BindFramebuffer(t,id uint32)error{return b.two("glBindFramebuffer",t,id)}
func(b *labEGLBackend) FramebufferTexture2D(t,a,tt,id uint32,l int32)error{return labError(C.lab_fbo_attach(b.g,C.uint(t),C.uint(a),C.uint(tt),C.uint(id),C.int(l)))}
func(b *labEGLBackend) CheckFramebufferStatus(t uint32)(uint32,error){var v C.uint;e:=labError(C.lab_fbo_status(b.g,C.uint(t),&v));return uint32(v),e}
func(b *labEGLBackend) ReadBuffer(v uint32)error{return b.one("glReadBuffer",v)}
func(b *labEGLBackend) BlitFramebuffer(r [8]int32,m,f uint32)error{return labError(C.lab_blit(b.g,C.int(r[0]),C.int(r[1]),C.int(r[2]),C.int(r[3]),C.int(r[4]),C.int(r[5]),C.int(r[6]),C.int(r[7]),C.uint(m),C.uint(f)))}

func(b *labEGLBackend) ActiveTexture(t uint32)error{return b.one("glActiveTexture",t)}
func(b *labEGLBackend) PixelStore(p uint32,v int32)error{return b.two("glPixelStorei",p,uint32(v))}
func(b *labEGLBackend) GenerateMipmap(t uint32)error{return b.one("glGenerateMipmap",t)}
func(b *labEGLBackend) UnpackBufferBound()(bool,error){v,e:=b.QueryInteger(0x88ef);return v!=0,e}
func(b *labEGLBackend) UploadTexture(t textureUpload)error{
 var p unsafe.Pointer;if len(t.data)>0{p=unsafe.Pointer(&t.data[0])}
 if t.layered{if t.sub{return labError(C.lab_tex_sub3(b.g,C.uint(t.target),C.int(t.level),C.int(t.x),C.int(t.y),C.int(t.z),C.int(t.width),C.int(t.height),C.int(t.depth),C.uint(t.format),C.uint(t.kind),p))};return labError(C.lab_tex_image3(b.g,C.uint(t.target),C.int(t.level),C.int(t.internal),C.int(t.width),C.int(t.height),C.int(t.depth),C.uint(t.format),C.uint(t.kind),p))}
 if t.sub{return labError(C.lab_tex_sub2(b.g,C.uint(t.target),C.int(t.level),C.int(t.x),C.int(t.y),C.int(t.width),C.int(t.height),C.uint(t.format),C.uint(t.kind),p))};return labError(C.lab_tex_image2(b.g,C.uint(t.target),C.int(t.level),C.int(t.internal),C.int(t.width),C.int(t.height),C.uint(t.format),C.uint(t.kind),p))
}

func(b *labEGLBackend) CreateQuery()(uint32,error){var id C.uint;e:=labError(C.lab_gen_query(b.g,&id));return uint32(id),e}
func(b *labEGLBackend) DeleteQuery(id uint32)error{return labError(C.lab_del_query(b.g,C.uint(id)))}

func (b *labEGLBackend) UniformLocation(program uint32,name string)(int32,error){p:=C.CString(name);defer C.free(unsafe.Pointer(p));var v C.int;e:=labError(C.lab_uniform_loc(b.g,C.uint(program),p,&v));return int32(v),e}
func (b *labEGLBackend) UniformBlockIndex(program uint32,name string)(uint32,error){p:=C.CString(name);defer C.free(unsafe.Pointer(p));var v C.uint;e:=labError(C.lab_uniform_block_index(b.g,C.uint(program),p,&v));return uint32(v),e}
func (b *labEGLBackend) UniformBlockBinding(program,index,binding uint32)error{return labError(C.lab_uniform_block_binding(b.g,C.uint(program),C.uint(index),C.uint(binding)))}
func (b *labEGLBackend) SetUniform(loc int32,s uniformSpec,count int32,data []uint32)error{
 p:=C.CString(s.vectorName());defer C.free(unsafe.Pointer(p));var ptr unsafe.Pointer;if len(data)>0{ptr=unsafe.Pointer(&data[0])};matrix:=C.int(0);if s.matrix{matrix=1};return labError(C.lab_uniform(b.g,p,C.int(loc),C.int(count),C.int(s.kind),matrix,ptr))
}

func(b *labEGLBackend)BindBufferBase(target,index,buffer uint32)error{return labError(C.lab_bind_buffer_base(b.g,C.uint(target),C.uint(index),C.uint(buffer)))}
func(b *labEGLBackend)BindBufferRange(target,index,buffer uint32,offset,size uint64)error{return labError(C.lab_bind_buffer_range(b.g,C.uint(target),C.uint(index),C.uint(buffer),C.intptr_t(offset),C.intptr_t(size)))}

func(b *labEGLBackend) IndexedBufferSize(target,buffer uint32)(uint64,error){var size C.int;e:=labError(C.lab_indexed_buffer_size(b.g,C.uint(target),C.uint(buffer),&size));if e!=nil{return 0,e};if size<0{return 0,fmt.Errorf("negative buffer size")};return uint64(size),nil}

func(b *labEGLBackend)VertexAttrib4f(index uint32,v [4]float32)error{return labError(C.lab_vertex_attrib_4f(b.g,C.uint(index),C.float(v[0]),C.float(v[1]),C.float(v[2]),C.float(v[3])))}
func(b *labEGLBackend)VertexAttribI4ui(index uint32,v [4]uint32)error{return labError(C.lab_vertex_attrib_i4ui(b.g,C.uint(index),C.uint(v[0]),C.uint(v[1]),C.uint(v[2]),C.uint(v[3])))}
func(b *labEGLBackend)VertexAttribIPointer(index uint32,size int32,kind uint32,stride int32,offset uint32)error{return labError(C.lab_vertex_attrib_i(b.g,C.uint(index),C.int(size),C.uint(kind),C.int(stride),C.uint(offset)))}

func(b *labEGLBackend)FenceSync(condition,flags uint32)(uint32,error){
 if len(b.syncs)>=maxGeometryObjects||b.nextSync==^uint32(0){return 0,fmt.Errorf("sync object limit")};var p unsafe.Pointer;if e:=labError(C.lab_fence_sync(b.g,C.uint(condition),C.uint(flags),&p));e!=nil{return 0,e};if p==nil{return 0,fmt.Errorf("fence returned null")};if b.syncs==nil{b.syncs=map[uint32]unsafe.Pointer{}};b.nextSync++;b.syncs[b.nextSync]=p;return b.nextSync,nil
}
func(b *labEGLBackend)DeleteSync(id uint32)error{p,ok:=b.syncs[id];if !ok{return fmt.Errorf("invalid sync handle")};if e:=labError(C.lab_delete_sync(b.g,p));e!=nil{return e};delete(b.syncs,id);return nil}
func(b *labEGLBackend)ClientWaitSync(id,flags uint32,timeout uint64)(uint32,error){p,ok:=b.syncs[id];if !ok{return syncWaitFailed,fmt.Errorf("invalid sync handle")};var v C.uint;e:=labError(C.lab_client_wait_sync(b.g,p,C.uint(flags),C.uint64_t(timeout),&v));return uint32(v),e}
func(b *labEGLBackend)SyncParameter(id,pname uint32)(int32,error){p,ok:=b.syncs[id];if !ok{return 0,fmt.Errorf("invalid sync handle")};var v C.int;e:=labError(C.lab_sync_parameter(b.g,p,C.uint(pname),&v));return int32(v),e}
func(b *labEGLBackend)Finish()error{return labError(C.lab_finish(b.g))}
func(b *labEGLBackend)Flush()error{if b.g==nil{return fmt.Errorf("closed EGL backend")};return labError(C.lab_flush(b.g))}

func (b *labEGLBackend) RasterState(name string, x [4]uint32, f [4]float32) error {
 var op C.uint
 switch name {
 case "glBlendEquation", "glCullFace", "glDepthFunc", "glFrontFace", "glStencilMask":op=0
 case "glBlendFunc":op=1
 case "glBlendFuncSeparate":op=2
 case "glBlendColor":op=3
 case "glClearDepthf":op=4
 case "glClearStencil":op=5
 case "glColorMask":op=6
 case "glDepthMask":op=7
 case "glStencilFunc":op=8
 case "glStencilOp":op=9
 case "glTexParameterf":op=10
 default:return fmt.Errorf("unknown raster state %s",name)
 }
 p:=C.CString(name);defer C.free(unsafe.Pointer(p))
 return labError(C.lab_raster(b.g,p,op,C.uint(x[0]),C.uint(x[1]),C.uint(x[2]),C.uint(x[3]),C.float(f[0]),C.float(f[1]),C.float(f[2]),C.float(f[3])))
}
func (b *labEGLBackend) ClearFloatBuffer(buffer uint32, drawbuffer int32, values []float32) error {
 if len(values)==0{return fmt.Errorf("empty clear buffer")}
 return labError(C.lab_clear_float_buffer(b.g,C.uint(buffer),C.int(drawbuffer),(*C.float)(unsafe.Pointer(&values[0]))))
}

func(b *labEGLBackend) CreateRenderbuffer()(uint32,error){var id C.uint;e:=labError(C.lab_gen_rb(b.g,&id));return uint32(id),e}
func(b *labEGLBackend) DeleteRenderbuffer(id uint32)error{return labError(C.lab_del_rb(b.g,C.uint(id)))}
func(b *labEGLBackend) BindRenderbuffer(t,id uint32)error{return b.two("glBindRenderbuffer",t,id)}
func(b *labEGLBackend) RenderbufferStorage(t,f uint32,w,h,s int32,ms bool)error{m:=0;if ms{m=1};return labError(C.lab_rb_storage(b.g,C.uint(t),C.uint(f),C.int(w),C.int(h),C.int(s),C.int(m)))}
func(b *labEGLBackend) FramebufferRenderbuffer(t,a,rt,id uint32)error{return labError(C.lab_fbo_rb(b.g,C.uint(t),C.uint(a),C.uint(rt),C.uint(id)))}
func(b *labEGLBackend) FramebufferTextureLayer(t,a,id uint32,l,layer int32)error{return labError(C.lab_fbo_layer(b.g,C.uint(t),C.uint(a),C.uint(id),C.int(l),C.int(layer)))}
func(b *labEGLBackend) DrawBuffers(ids []uint32)error{var p *C.uint;if len(ids)>0{p=(*C.uint)(unsafe.Pointer(&ids[0]))};return labError(C.lab_draw_buffers(b.g,C.int(len(ids)),p))}

func(b *labEGLBackend) BoundBuffer(target,binding uint32)(uint32,error){v,e:=b.QueryInteger(binding);return uint32(v),e}
func(b *labEGLBackend) BoundBufferSize(target uint32)(uint64,error){var n C.int;e:=labError(C.lab_bound_buffer_size(b.g,C.uint(target),&n));if e!=nil{return 0,e};if n<0{return 0,fmt.Errorf("negative buffer size")};return uint64(n),nil}
func(b *labEGLBackend) ReadBoundBuffer(target uint32,off int,data []byte)error{if len(data)==0{return nil};return labError(C.lab_read_bound_buffer(b.g,C.uint(target),C.intptr_t(off),C.intptr_t(len(data)),unsafe.Pointer(&data[0])))}
