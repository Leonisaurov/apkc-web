#include <EGL/egl.h>
#include <GLES2/gl2.h>
#include <hardware/gralloc.h>
#include <system/window.h>
#include <stdarg.h>
#include <errno.h>
#include <string.h>
#include "HostConnection.h"
extern "C" gralloc_module_t HMI;
// Explicit ABI fixture: this is NOT android::Surface or BufferQueue.
// The original EGL driver calls real ANativeWindow ABI callbacks. Buffers
// and pixel synchronization use actual source gralloc, not fabricated handles.
struct Window {
    ANativeWindow win;
    ANativeWindowBuffer buffers[2];
    int refs=1,active=-1,next=0,dequeued=0,queued=0,cancelled=0,connected=0,error=0;
    static Window* self(ANativeWindow* w){return reinterpret_cast<Window*>(w);}
    static Window* self(android_native_base_t* b){return reinterpret_cast<Window*>(b);}
    static void inc(android_native_base_t* b){++self(b)->refs;}
    static void dec(android_native_base_t* b){--self(b)->refs;}
    static int query(const ANativeWindow*,int what,int* value){
        if(!value)return -EINVAL;
        switch(what){
            case NATIVE_WINDOW_WIDTH:case NATIVE_WINDOW_HEIGHT:
            case NATIVE_WINDOW_DEFAULT_WIDTH:case NATIVE_WINDOW_DEFAULT_HEIGHT:*value=32;return 0;
            case NATIVE_WINDOW_FORMAT:*value=HAL_PIXEL_FORMAT_RGBA_8888;return 0;
            case NATIVE_WINDOW_MIN_UNDEQUEUED_BUFFERS:*value=1;return 0;
            case NATIVE_WINDOW_QUEUES_TO_WINDOW_COMPOSER:*value=0;return 0;
            case NATIVE_WINDOW_CONCRETE_TYPE:*value=NATIVE_WINDOW_FRAMEBUFFER;return 0;
            case NATIVE_WINDOW_TRANSFORM_HINT:case NATIVE_WINDOW_CONSUMER_RUNNING_BEHIND:
            case NATIVE_WINDOW_CONSUMER_USAGE_BITS:case NATIVE_WINDOW_DEFAULT_DATASPACE:
            case NATIVE_WINDOW_BUFFER_AGE:*value=0;return 0;
            case NATIVE_WINDOW_IS_VALID:*value=1;return 0;
            default:return -EINVAL;
        }
    }
    static int perform(ANativeWindow* w,int op,...){
        Window* s=self(w);va_list va;va_start(va,op);int rc=-EINVAL;
        switch(op){
            case NATIVE_WINDOW_API_CONNECT:if(va_arg(va,int)==NATIVE_WINDOW_API_EGL&&!s->connected){s->connected=1;rc=0;}break;
            case NATIVE_WINDOW_API_DISCONNECT:if(va_arg(va,int)==NATIVE_WINDOW_API_EGL&&s->connected){s->connected=0;rc=0;}break;
            case NATIVE_WINDOW_SET_BUFFERS_FORMAT:{int v=va_arg(va,int);if(v==0||v==HAL_PIXEL_FORMAT_RGBA_8888)rc=0;break;}
            case NATIVE_WINDOW_SET_USAGE:{unsigned v=va_arg(va,unsigned);unsigned allowed=GRALLOC_USAGE_HW_RENDER|GRALLOC_USAGE_HW_TEXTURE|GRALLOC_USAGE_SW_READ_OFTEN|GRALLOC_USAGE_SW_WRITE_OFTEN;if(!(v&~allowed))rc=0;break;}
            case NATIVE_WINDOW_SET_BUFFERS_DATASPACE:if(va_arg(va,int)==0)rc=0;break;
        }
        va_end(va);return rc;
    }
    static int dequeue(ANativeWindow* w,ANativeWindowBuffer** out,int* fence){
        auto s=self(w);if(s->active!=-1||!out||!fence)return -EINVAL;
        s->active=s->next;s->next^=1;*out=&s->buffers[s->active];*fence=-1;++s->dequeued;return 0;
    }
    static int dequeueOld(ANativeWindow* w,ANativeWindowBuffer** out){int f;return dequeue(w,out,&f);}
    static int queue(ANativeWindow* w,ANativeWindowBuffer* b,int fence){
        auto s=self(w);if(fence!=-1||s->active<0||b!=&s->buffers[s->active])return -EINVAL;
        const unsigned char colors[3][4]={{31,97,211,255},{219,61,33,255},{43,203,109,255}};
        if(s->queued>=3)return -EINVAL;
        void* addr=nullptr;
        int rc=HMI.lock(&HMI,b->handle,GRALLOC_USAGE_SW_READ_OFTEN|GRALLOC_USAGE_SW_WRITE_OFTEN,0,0,32,32,&addr);
        if(rc||!addr){s->error=1;return -EIO;}
        const unsigned char* p=(const unsigned char*)addr;
        for(int i=0;i<32*32;i++)if(memcmp(p+i*4,colors[s->queued],4)){s->error=2;break;}
        if(HMI.unlock(&HMI,b->handle))s->error=3;
        ++s->queued;s->active=-1;return s->error?-EIO:0;
    }
    static int queueOld(ANativeWindow* w,ANativeWindowBuffer* b){return queue(w,b,-1);}
    static int cancel(ANativeWindow* w,ANativeWindowBuffer* b,int fence){
        auto s=self(w);if(fence!=-1||s->active<0||b!=&s->buffers[s->active])return -EINVAL;
        s->active=-1;++s->cancelled;return 0;
    }
    static int cancelOld(ANativeWindow* w,ANativeWindowBuffer* b){return cancel(w,b,-1);}
    static int interval(ANativeWindow*,int i){return i==0||i==1?0:-EINVAL;}
    static int lockOld(ANativeWindow*,ANativeWindowBuffer*){return 0;}
    Window(){
        win.common.incRef=inc;win.common.decRef=dec;
        win.query=query;win.perform=perform;win.setSwapInterval=interval;
        win.dequeueBuffer=dequeue;win.dequeueBuffer_DEPRECATED=dequeueOld;
        win.queueBuffer=queue;win.queueBuffer_DEPRECATED=queueOld;
        win.cancelBuffer=cancel;win.cancelBuffer_DEPRECATED=cancelOld;
        win.lockBuffer_DEPRECATED=lockOld;
    }
};
extern "C" __attribute__((visibility("default"))) unsigned long goldfish_live(unsigned version,unsigned red,unsigned green,unsigned blue){
    (void)version;(void)red;(void)green;(void)blue;
    auto fail=[](unsigned stage)->unsigned long{return (stage<<16)|(unsigned)eglGetError();};
    alloc_device_t* dev=nullptr;if(gralloc_open(&HMI.common,&dev)||!dev)return 0x10000;
    Window w;
    const int usage=GRALLOC_USAGE_HW_RENDER|GRALLOC_USAGE_HW_TEXTURE|GRALLOC_USAGE_SW_READ_OFTEN|GRALLOC_USAGE_SW_WRITE_OFTEN;
    for(int i=0;i<2;i++){
        buffer_handle_t handle=nullptr;int stride=0;
        if(dev->alloc(dev,32,32,HAL_PIXEL_FORMAT_RGBA_8888,usage,&handle,&stride)||!handle||stride!=32)return 0x20000+i;
        auto& b=w.buffers[i];b.width=32;b.height=32;b.stride=stride;b.format=HAL_PIXEL_FORMAT_RGBA_8888;b.usage=usage;b.handle=handle;
    }
    EGLDisplay d=eglGetDisplay(EGL_DEFAULT_DISPLAY);if(d==EGL_NO_DISPLAY)return fail(3);
    EGLint major=0,minor=0;if(!eglInitialize(d,&major,&minor))return fail(4);
    EGLint attrs[]={EGL_SURFACE_TYPE,EGL_WINDOW_BIT,EGL_RENDERABLE_TYPE,EGL_OPENGL_ES2_BIT,EGL_NONE};
    EGLConfig cfg=(EGLConfig)1;EGLint n=0;
    if(!eglChooseConfig(d,attrs,&cfg,1,&n)||n!=1)return fail(5);
    EGLSurface surface=eglCreateWindowSurface(d,cfg,(EGLNativeWindowType)&w.win,nullptr);
    if(surface==EGL_NO_SURFACE)return fail(6);
    EGLint ca[]={EGL_CONTEXT_CLIENT_VERSION,2,EGL_NONE};
    EGLContext ctx=eglCreateContext(d,cfg,EGL_NO_CONTEXT,ca);if(ctx==EGL_NO_CONTEXT)return fail(7);
    if(!eglMakeCurrent(d,surface,surface,ctx))return fail(8);
    const unsigned char colors[3][4]={{31,97,211,255},{219,61,33,255},{43,203,109,255}};
    for(int i=0;i<3;i++){
        glViewport(0,0,32,32);glClearColor(colors[i][0]/255.f,colors[i][1]/255.f,colors[i][2]/255.f,1.f);glClear(GL_COLOR_BUFFER_BIT);
        if(glGetError())return 0x90000+i;
        if(!eglSwapBuffers(d,surface))return fail(10+i);
        if(w.error||w.queued!=i+1)return 0xd0000+(w.error<<8)+w.queued;
    }
    if(!eglMakeCurrent(d,EGL_NO_SURFACE,EGL_NO_SURFACE,EGL_NO_CONTEXT))return fail(14);
    if(!eglDestroySurface(d,surface)||!eglDestroyContext(d,ctx)||!eglTerminate(d))return fail(15);
    if(w.dequeued!=4||w.queued!=3||w.cancelled!=1||w.active!=-1||w.refs!=1||w.error)return 0x100000+(w.refs<<8)+w.cancelled;
    for(auto& b:w.buffers)if(dev->free(dev,b.handle))return 0x110000;
    if(gralloc_close(dev))return 0x120000;
    HostConnection::exit();return 0;
}
