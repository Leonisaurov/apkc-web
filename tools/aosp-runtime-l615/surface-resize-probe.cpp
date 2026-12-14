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
extern "C" __attribute__((visibility("default"))) unsigned long goldfish_live(unsigned,unsigned,unsigned,unsigned){
    constexpr int W=32,H=32;
    auto fail=[](unsigned stage)->unsigned long{return (stage<<16)|(unsigned)eglGetError();};
    {
        sp<IGraphicBufferProducer> producer;sp<IGraphicBufferConsumer> consumer;
        BufferQueue::createBufferQueue(&producer,&consumer);
        if(producer==nullptr||consumer==nullptr)return 0x10000;
        if(consumer->setDefaultBufferSize(W,H)||consumer->setDefaultBufferFormat(HAL_PIXEL_FORMAT_RGBA_8888)||consumer->setMaxAcquiredBufferCount(1)||consumer->setConsumerUsageBits(GRALLOC_USAGE_SW_READ_OFTEN))return 0x20000;
        sp<Listener> listener=new Listener;
        if(consumer->consumerConnect(listener,false))return 0x30000;
        sp<Surface> surface=new Surface(producer,false);
        EGLDisplay d=eglGetDisplay(EGL_DEFAULT_DISPLAY);if(d==EGL_NO_DISPLAY)return fail(4);
        EGLint major=0,minor=0;if(!eglInitialize(d,&major,&minor))return fail(5);
        EGLint attrs[]={EGL_SURFACE_TYPE,EGL_WINDOW_BIT,EGL_RENDERABLE_TYPE,EGL_OPENGL_ES2_BIT,EGL_NONE};
        EGLConfig cfg=(EGLConfig)1;EGLint n=0;
        if(!eglChooseConfig(d,attrs,&cfg,1,&n)||n!=1)return fail(6);
        EGLSurface es=eglCreateWindowSurface(d,cfg,(EGLNativeWindowType)surface.get(),nullptr);if(es==EGL_NO_SURFACE)return fail(7);
        EGLint ca[]={EGL_CONTEXT_CLIENT_VERSION,2,EGL_NONE};
        EGLContext ctx=eglCreateContext(d,cfg,EGL_NO_CONTEXT,ca);if(ctx==EGL_NO_CONTEXT)return fail(8);
        if(!eglMakeCurrent(d,es,es,ctx))return fail(9);
        sp<GraphicBuffer> slots[BufferQueueDefs::NUM_BUFFER_SLOTS];
        const unsigned char colors[4][4]={{31,97,211,255},{219,61,33,255},{43,203,109,255},{97,31,211,255}};
        int observed[4]={-1,-1,-1,-1};
        for(int i=0;i<4;i++){
            const int width=i<2?32:48, height=32;
            if(i==1 && native_window_set_buffers_dimensions(surface.get(),48,32)!=NO_ERROR)return 0x200000;
            EGLint ew=0,eh=0;
            if(!eglQuerySurface(d,es,EGL_WIDTH,&ew)||!eglQuerySurface(d,es,EGL_HEIGHT,&eh)||ew!=width||eh!=height)return 0x210000+i;
            glViewport(0,0,width,height);glClearColor(colors[i][0]/255.f,colors[i][1]/255.f,colors[i][2]/255.f,1.f);glClear(GL_COLOR_BUFFER_BIT);
            if(glGetError())return 0xa0000+i;
            if(!eglSwapBuffers(d,es))return fail(11+i);
            BufferItem item;
            status_t acq=consumer->acquireBuffer(&item,0,0);
            if(acq||item.mSlot<0||item.mSlot>=BufferQueueDefs::NUM_BUFFER_SLOTS||item.mFrameNumber!=(uint64_t)i+1)return 0xe0000|(unsigned short)-acq;
            if(item.mGraphicBuffer!=nullptr)slots[item.mSlot]=item.mGraphicBuffer;
            auto buffer=slots[item.mSlot];if(buffer==nullptr||buffer->getWidth()!=width||buffer->getHeight()!=height||buffer->getStride()!=width)return 0xf0000;
            if(item.mFence==nullptr||item.mFence->wait(0)!=NO_ERROR)return 0x100000;
            void* ptr=nullptr;if(buffer->lock(GRALLOC_USAGE_SW_READ_OFTEN,&ptr)||!ptr)return 0x110000+i;
            const unsigned char* pixels=(const unsigned char*)ptr;
            for(int p=0;p<width*height;p++)if(memcmp(pixels+p*4,colors[i],4))return 0x120000+(i<<12)+p;
            if(buffer->unlock()!=NO_ERROR)return 0x130000+i;
            if(consumer->releaseBuffer(item.mSlot,item.mFrameNumber,EGL_NO_DISPLAY,EGL_NO_SYNC_KHR,Fence::NO_FENCE)!=NO_ERROR)return 0x140000+i;
            observed[i]=item.mSlot;
        }
        if(listener->frames!=4||observed[0]==observed[1])return 0x150000;
        if(!eglMakeCurrent(d,EGL_NO_SURFACE,EGL_NO_SURFACE,EGL_NO_CONTEXT))return fail(22);
        if(!eglDestroySurface(d,es)||!eglDestroyContext(d,ctx)||!eglTerminate(d))return fail(23);
        for(auto& b:slots)b.clear();
        if(consumer->consumerDisconnect()!=NO_ERROR)return 0x180000;
        surface.clear();producer.clear();consumer.clear();
        if(apkc_service_calls()!=0x10001)return 0x190000;
    }
    HostConnection::exit();return 0;
}
