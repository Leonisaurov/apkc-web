// Real AOSP Surface/BufferQueue/GraphicBuffer/EGL over reconstructed
// local HIDL graphics providers. No fake ANativeWindow callbacks.
#include <EGL/egl.h>
#include <EGL/eglext.h>
#include <GLES2/gl2.h>
#include <GLES2/gl2ext.h>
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
#include "RenderEngine/Mesh.h"
#include "RenderEngine/Texture.h"
#include "RenderEngine/ProgramCache.h"
#include <math/vec2.h>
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
// Two independent GPU producer queues and one compositor output queue.
// Input pixels are never locked or uploaded by the guest CPU.
struct Queue {
    sp<IGraphicBufferProducer> producer;
    sp<IGraphicBufferConsumer> consumer;
    sp<Surface> surface;
    sp<Listener> listener;
    sp<GraphicBuffer> slots[BufferQueueDefs::NUM_BUFFER_SLOTS];
    EGLSurface es=EGL_NO_SURFACE; EGLContext ctx=EGL_NO_CONTEXT;
    int w=0,h=0; unsigned frames=0;
    BufferItem item;
    sp<GraphicBuffer> held;
    int init(EGLDisplay d,EGLConfig cfg,int width,int height,uint64_t usage){
        w=width;h=height;
        BufferQueue::createBufferQueue(&producer,&consumer);
        if(producer==nullptr||consumer==nullptr)return 1;
        if(consumer->setDefaultBufferSize(w,h)||consumer->setDefaultBufferFormat(HAL_PIXEL_FORMAT_RGBA_8888)||consumer->setMaxAcquiredBufferCount(1)||consumer->setConsumerUsageBits(usage))return 2;
        listener=new Listener;
        if(consumer->consumerConnect(listener,false))return 3;
        surface=new Surface(producer,false);
        es=eglCreateWindowSurface(d,cfg,(EGLNativeWindowType)surface.get(),nullptr);if(es==EGL_NO_SURFACE)return 4;
        EGLint ca[]={EGL_CONTEXT_CLIENT_VERSION,2,EGL_NONE};
        ctx=eglCreateContext(d,cfg,EGL_NO_CONTEXT,ca);if(ctx==EGL_NO_CONTEXT)return 5;
        return 0;
    }
    bool current(EGLDisplay d){return eglMakeCurrent(d,es,es,ctx)==EGL_TRUE;}
    unsigned swapAcquire(EGLDisplay d){
        if(glGetError()||!eglSwapBuffers(d,es))return 1;
        if(consumer->acquireBuffer(&item,0,0)||item.mSlot<0||item.mSlot>=BufferQueueDefs::NUM_BUFFER_SLOTS||item.mFrameNumber!=frames+1)return 2;
        if(item.mGraphicBuffer!=nullptr)slots[item.mSlot]=item.mGraphicBuffer;
        held=slots[item.mSlot];
        if(held==nullptr||held->getWidth()!=w||held->getHeight()!=h||held->getStride()!=w)return 3;
        if(item.mFence==nullptr||item.mFence->wait(0)!=NO_ERROR)return 4;
        ++frames;if(listener->frames!=frames)return 5;
        return 0;
    }
    bool release(){
        if(held==nullptr)return false;
        if(consumer->releaseBuffer(item.mSlot,item.mFrameNumber,EGL_NO_DISPLAY,EGL_NO_SYNC_KHR,Fence::NO_FENCE)!=NO_ERROR)return false;
        held.clear();item.mGraphicBuffer.clear();return true;
    }
    bool finish(EGLDisplay d){
        if(held!=nullptr||!eglMakeCurrent(d,EGL_NO_SURFACE,EGL_NO_SURFACE,EGL_NO_CONTEXT))return false;
        if(!eglDestroySurface(d,es)||!eglDestroyContext(d,ctx))return false;
        for(auto& b:slots)b.clear();
        if(consumer->consumerDisconnect()!=NO_ERROR)return false;
        surface.clear();producer.clear();consumer.clear();listener.clear();return true;
    }
};
extern "C" __attribute__((visibility("default"))) unsigned long goldfish_live(unsigned,unsigned,unsigned,unsigned){
    constexpr int W=32,H=32;
    EGLDisplay d=eglGetDisplay(EGL_DEFAULT_DISPLAY);if(d==EGL_NO_DISPLAY)return 0x10000;
    EGLint major=0,minor=0;if(!eglInitialize(d,&major,&minor))return 0x20000;
    EGLint attrs[]={EGL_SURFACE_TYPE,EGL_WINDOW_BIT,EGL_RENDERABLE_TYPE,EGL_OPENGL_ES2_BIT,EGL_NONE};
    EGLConfig cfg=(EGLConfig)1;EGLint n=0;if(!eglChooseConfig(d,attrs,&cfg,1,&n)||n!=1)return 0x30000;
    {
        Queue a,b,out;
        unsigned r=a.init(d,cfg,16,16,GRALLOC_USAGE_HW_TEXTURE);if(r)return 0x40000|r;
        r=b.init(d,cfg,16,16,GRALLOC_USAGE_HW_TEXTURE);if(r)return 0x50000|r;
        r=out.init(d,cfg,W,H,GRALLOC_USAGE_SW_READ_OFTEN);if(r)return 0x60000|r;
        if(!out.current(d))return 0x70000;
        auto createImage=reinterpret_cast<PFNEGLCREATEIMAGEKHRPROC>(eglGetProcAddress("eglCreateImageKHR"));
        auto destroyImage=reinterpret_cast<PFNEGLDESTROYIMAGEKHRPROC>(eglGetProcAddress("eglDestroyImageKHR"));
        auto bindImage=reinterpret_cast<PFNGLEGLIMAGETARGETTEXTURE2DOESPROC>(eglGetProcAddress("glEGLImageTargetTexture2DOES"));
        if(!createImage||!destroyImage||!bindImage)return 0x80000;
        {
            ScopedRenderEngine scoped;RenderEngine& re=scoped;
            re.setViewportAndProjection(W,H,Rect(W,H),H,false,Transform::ROT_0);
            (void)ProgramCache::getInstance();
            if(glGetError())return 0x90000;
            Mesh mesh(Mesh::TRIANGLE_STRIP,4,2,2);
            auto xy=mesh.getPositionArray<vec2>(),uv=mesh.getTexCoordArray<vec2>();
            uv[0]=vec2(0,0);uv[1]=vec2(1,0);uv[2]=vec2(0,1);uv[3]=vec2(1,1);
            GLuint tex[2]={};glGenTextures(2,tex);
            int firstA=-1,firstB=-1;
            for(int i=0;i<3;i++){
                if(!a.current(d))return 0xa0000;
                glViewport(0,0,16,16);glDisable(GL_SCISSOR_TEST);
                glClearColor(1,0,0,1);glClear(GL_COLOR_BUFFER_BIT);
                glEnable(GL_SCISSOR_TEST);glScissor(0,8,16,8);
                glClearColor(1,1,0,1);glClear(GL_COLOR_BUFFER_BIT);glDisable(GL_SCISSOR_TEST);
                if((r=a.swapAcquire(d)))return 0xb0000|r;
                if(!b.current(d))return 0xc0000;
                glViewport(0,0,16,16);glDisable(GL_SCISSOR_TEST);
                const float k=128.f/255.f;
                glClearColor(i==1?k:0,0,k,k);glClear(GL_COLOR_BUFFER_BIT);
                glEnable(GL_SCISSOR_TEST);glScissor(0,0,8,16);
                glClearColor(0,k,i==2?k:0,k);glClear(GL_COLOR_BUFFER_BIT);glDisable(GL_SCISSOR_TEST);
                if((r=b.swapAcquire(d)))return 0xd0000|r;
                if(i==0){firstA=a.item.mSlot;firstB=b.item.mSlot;}
                if(i==1&&(a.item.mSlot==firstA||b.item.mSlot==firstB))return 0xe0000;
                if(!out.current(d))return 0xf0000;
                re.disableScissor();re.clearWithColor(0,0,0,1);
                Queue* srcs[2]={&a,&b};
                for(int j=0;j<2;j++){
                    EGLImageKHR im=createImage(d,EGL_NO_CONTEXT,EGL_NATIVE_BUFFER_ANDROID,
                        reinterpret_cast<EGLClientBuffer>(srcs[j]->held->getNativeBuffer()),nullptr);
                    if(im==EGL_NO_IMAGE_KHR)return 0x100000+j;
                    glBindTexture(GL_TEXTURE_EXTERNAL_OES,tex[j]);
                    bindImage(GL_TEXTURE_EXTERNAL_OES,reinterpret_cast<GLeglImageOES>(im));
                    if(!destroyImage(d,im)||glGetError())return 0x110000+j;
                    Texture texture(Texture::TEXTURE_EXTERNAL,tex[j]);texture.setDimensions(16,16);texture.setFiltering(false);
                    int x0=j?12:4,y0=j?12:4;
                    xy[0]=vec2(x0,y0);xy[1]=vec2(x0+16,y0);
                    xy[2]=vec2(x0,y0+16);xy[3]=vec2(x0+16,y0+16);
                    re.setupLayerTexturing(texture);re.setupLayerBlending(true,j==0,255);re.drawMesh(mesh);
                    re.disableTexturing();re.disableBlending();
                }
                re.flush();
                if((r=out.swapAcquire(d)))return 0x120000|r;
                void* ptr=nullptr;if(out.held->lock(GRALLOC_USAGE_SW_READ_OFTEN,&ptr)||!ptr)return 0x130000;
                for(int y=0;y<H;y++)for(int x=0;x<W;x++){
                    unsigned char want[4]={0,0,0,255};
                    if(x>=4&&x<20&&y>=4&&y<20){want[0]=255;if(y>=12)want[1]=255;}
                    if(x>=12&&x<28&&y>=12&&y<28){
                        want[0]=want[0]?127:0;want[1]=want[1]?127:0;
                        if(x<20){want[1]+=128;if(i==2)want[2]=128;}
                        else {want[2]=128;if(i==1)want[0]+=128;}
                    }
                    if(memcmp((unsigned char*)ptr+(y*W+x)*4,want,4))return 0x200000+(i<<12)+y*W+x;
                }
                if(out.held->unlock()!=NO_ERROR||!out.release()||!a.release()||!b.release())return 0x140000;
            }
            glDeleteTextures(2,tex);if(glGetError())return 0x150000;
        }
        if(!a.finish(d)||!b.finish(d)||!out.finish(d))return 0x160000;
        if(a.frames!=3||b.frames!=3||out.frames!=3||apkc_service_calls()!=0x10001)return 0x170000;
    }
    if(!eglTerminate(d))return 0x180000;
    HostConnection::exit();return 0;
}
