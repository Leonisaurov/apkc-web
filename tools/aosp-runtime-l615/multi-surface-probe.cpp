// Real AOSP Surface/BufferQueue/GraphicBuffer/EGL over reconstructed
// local HIDL graphics providers. No fake ANativeWindow callbacks.
#include <EGL/egl.h>
#include <GLES2/gl2.h>
#include <gui/BufferQueue.h>
#include <gui/BufferItem.h>
#include <gui/IConsumerListener.h>
#include <gui/Surface.h>
#include <ui/GraphicBuffer.h>
#include <ui/Fence.h>
#include <system/window.h>
#include <hardware/gralloc.h>
#include "HostConnection.h"
#include <string.h>
using namespace android;
extern "C" unsigned apkc_service_calls();
class Listener final:public BnConsumerListener {
public:
    unsigned frames=0,releases=0,sideband=0;
    void onFrameAvailable(const BufferItem&)override{++frames;}
    void onFrameReplaced(const BufferItem&)override{++frames;}
    void onBuffersReleased()override{++releases;}
    void onSidebandStreamChanged()override{++sideband;}
};
struct Queue {
    sp<IGraphicBufferProducer> producer;
    sp<IGraphicBufferConsumer> consumer;
    sp<Surface> surface;
    sp<Listener> listener;
    sp<GraphicBuffer> slots[BufferQueueDefs::NUM_BUFFER_SLOTS];
    EGLSurface es=EGL_NO_SURFACE;
    EGLContext ctx=EGL_NO_CONTEXT;
    unsigned frames=0;
    int w=0,h=0;
    int init(EGLDisplay d,EGLConfig cfg,int width,int height){
        w=width;h=height;
        BufferQueue::createBufferQueue(&producer,&consumer);
        if(producer==nullptr||consumer==nullptr)return 1;
        if(consumer->setDefaultBufferSize(w,h)||consumer->setDefaultBufferFormat(HAL_PIXEL_FORMAT_RGBA_8888)||consumer->setMaxAcquiredBufferCount(1)||consumer->setConsumerUsageBits(GRALLOC_USAGE_SW_READ_OFTEN))return 2;
        listener=new Listener;
        if(consumer->consumerConnect(listener,false))return 3;
        surface=new Surface(producer,false);
        es=eglCreateWindowSurface(d,cfg,(EGLNativeWindowType)surface.get(),nullptr);if(es==EGL_NO_SURFACE)return 4;
        EGLint ca[]={EGL_CONTEXT_CLIENT_VERSION,2,EGL_NONE};
        ctx=eglCreateContext(d,cfg,EGL_NO_CONTEXT,ca);if(ctx==EGL_NO_CONTEXT)return 5;
        return 0;
    }
    unsigned frame(EGLDisplay d,const unsigned char* expected,bool first){
        if(!eglMakeCurrent(d,es,es,ctx))return 1;
        if(first){glViewport(0,0,w,h);glClearColor(expected[0]/255.f,expected[1]/255.f,expected[2]/255.f,1);}
        // Clear color and viewport must survive context switches; deliberately
        // do not reissue either state on subsequent visits to this context.
        glClear(GL_COLOR_BUFFER_BIT);if(glGetError())return 2;
        if(!eglSwapBuffers(d,es))return 3;
        BufferItem item;status_t acq=consumer->acquireBuffer(&item,0,0);
        if(acq||item.mSlot<0||item.mSlot>=BufferQueueDefs::NUM_BUFFER_SLOTS||item.mFrameNumber!=frames+1)return 4;
        if(item.mGraphicBuffer!=nullptr)slots[item.mSlot]=item.mGraphicBuffer;
        auto buffer=slots[item.mSlot];
        if(buffer==nullptr||buffer->getWidth()!=w||buffer->getHeight()!=h||buffer->getStride()!=w)return 5;
        if(item.mFence==nullptr||item.mFence->wait(0)!=NO_ERROR)return 6;
        void* ptr=nullptr;if(buffer->lock(GRALLOC_USAGE_SW_READ_OFTEN,&ptr)||!ptr)return 7;
        for(int p=0;p<w*h;p++)if(memcmp((const unsigned char*)ptr+p*4,expected,4))return 0x1000+p;
        if(buffer->unlock()!=NO_ERROR)return 8;
        if(consumer->releaseBuffer(item.mSlot,item.mFrameNumber,EGL_NO_DISPLAY,EGL_NO_SYNC_KHR,Fence::NO_FENCE)!=NO_ERROR)return 9;
        ++frames;if(listener->frames!=frames)return 10;
        return 0;
    }
    bool finish(EGLDisplay d){
        if(!eglMakeCurrent(d,EGL_NO_SURFACE,EGL_NO_SURFACE,EGL_NO_CONTEXT))return false;
        if(!eglDestroySurface(d,es)||!eglDestroyContext(d,ctx))return false;
        for(auto& b:slots)b.clear();
        if(consumer->consumerDisconnect()!=NO_ERROR)return false;
        surface.clear();producer.clear();consumer.clear();listener.clear();
        return true;
    }
};
extern "C" __attribute__((visibility("default"))) unsigned long goldfish_live(unsigned,unsigned,unsigned,unsigned){
    EGLDisplay d=eglGetDisplay(EGL_DEFAULT_DISPLAY);if(d==EGL_NO_DISPLAY)return 0x10000;
    EGLint major=0,minor=0;if(!eglInitialize(d,&major,&minor))return 0x20000;
    EGLint attrs[]={EGL_SURFACE_TYPE,EGL_WINDOW_BIT,EGL_RENDERABLE_TYPE,EGL_OPENGL_ES2_BIT,EGL_NONE};
    EGLConfig cfg=(EGLConfig)1;EGLint n=0;if(!eglChooseConfig(d,attrs,&cfg,1,&n)||n!=1)return 0x30000;
    {
        Queue a,b;
        unsigned r=a.init(d,cfg,32,32);if(r)return 0x40000|r;
        r=b.init(d,cfg,48,24);if(r)return 0x50000|r;
        const unsigned char ac[4]={31,97,211,255},bc[4]={219,61,33,255};
        if((r=a.frame(d,ac,true)))return 0x60000|r;
        if((r=b.frame(d,bc,true)))return 0x70000|r;
        if((r=a.frame(d,ac,false)))return 0x80000|r;
        if(!a.finish(d))return 0x90000;
        if((r=b.frame(d,bc,false)))return 0xa0000|r;
        if(!b.finish(d))return 0xb0000;
        if(a.frames!=2||b.frames!=2||apkc_service_calls()!=0x10001)return 0xc0000;
    }
    if(!eglTerminate(d))return 0xd0000;
    HostConnection::exit();return 0;
}
