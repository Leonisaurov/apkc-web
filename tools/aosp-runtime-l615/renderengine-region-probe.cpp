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
#include "RenderEngine/GLES20RenderEngine.h"
#include "RenderEngine/RenderEngine.h"
#include <ui/Rect.h>
// Expose the protected destructor for a scoped component instance only.
// All rendering virtual methods and their actual implementations are inherited.
struct ScopedRenderEngine final:android::GLES20RenderEngine {
    ~ScopedRenderEngine() override = default;
};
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
        {
        ScopedRenderEngine scoped;
        RenderEngine& re=scoped;
        if(re.getMaxTextureSize()<W||re.getMaxViewportDims()<W||glGetError())return 0x200000;
        re.setViewportAndProjection(W,H,Rect(W,H),H,false,Transform::ROT_0);
        sp<GraphicBuffer> slots[BufferQueueDefs::NUM_BUFFER_SLOTS];
        const unsigned char background[4]={16,32,64,255};
        const unsigned char primary[4]={255,0,0,255};
        const unsigned char overlay[4]={0,255,0,255};
        int observed[3]={-1,-1,-1};
        for(int i=0;i<3;i++){
            // The original RenderEngine handles GL state, clears, scissor
            // clipping and flush. No host-side drawing or direct GLES bridge.
            re.disableScissor();
            re.clearWithColor(.0625f,.125f,.25f,1.f);
            re.setScissor(4+i*4,4,16,16);
            re.clearWithColor(1,0,0,1);
            re.setScissor(12,12+i*4,16,12);
            re.clearWithColor(0,1,0,1);
            re.disableScissor();
            re.flush();
            if(glGetError())return 0xa0000+i;
            if(!eglSwapBuffers(d,es))return fail(11+i);
            BufferItem item;
            status_t acq=consumer->acquireBuffer(&item,0,0);
            if(acq||item.mSlot<0||item.mSlot>=BufferQueueDefs::NUM_BUFFER_SLOTS||item.mFrameNumber!=(uint64_t)i+1)return 0xe0000|(unsigned short)-acq;
            if(item.mGraphicBuffer!=nullptr)slots[item.mSlot]=item.mGraphicBuffer;
            auto buffer=slots[item.mSlot];if(buffer==nullptr||buffer->getWidth()!=W||buffer->getHeight()!=H||buffer->getStride()!=W)return 0xf0000;
            if(item.mFence==nullptr||item.mFence->wait(0)!=NO_ERROR)return 0x100000;
            void* ptr=nullptr;if(buffer->lock(GRALLOC_USAGE_SW_READ_OFTEN,&ptr)||!ptr)return 0x110000+i;
            const unsigned char* pixels=(const unsigned char*)ptr;
            for(int y=0;y<H;y++)for(int x=0;x<W;x++){
                const unsigned char* want=background;
                if(x>=4+i*4&&x<20+i*4&&y>=4&&y<20)want=primary;
                if(x>=12&&x<28&&y>=12+i*4&&y<24+i*4)want=overlay;
                if(memcmp(pixels+(y*W+x)*4,want,4))return 0x220000+(i<<12)+y*W+x;
            }
            if(buffer->unlock()!=NO_ERROR)return 0x130000+i;
            if(consumer->releaseBuffer(item.mSlot,item.mFrameNumber,EGL_NO_DISPLAY,EGL_NO_SYNC_KHR,Fence::NO_FENCE)!=NO_ERROR)return 0x140000+i;
            observed[i]=item.mSlot;
        }
        if(listener->frames!=3||observed[0]==observed[1])return 0x150000;
        for(auto& b:slots)b.clear();
        }
        if(!eglMakeCurrent(d,EGL_NO_SURFACE,EGL_NO_SURFACE,EGL_NO_CONTEXT))return fail(22);
        if(!eglDestroySurface(d,es)||!eglDestroyContext(d,ctx)||!eglTerminate(d))return fail(23);
        if(consumer->consumerDisconnect()!=NO_ERROR)return 0x180000;
        surface.clear();producer.clear();consumer.clear();
        if(apkc_service_calls()!=0x10001)return 0x190000;
    }
    HostConnection::exit();return 0;
}
