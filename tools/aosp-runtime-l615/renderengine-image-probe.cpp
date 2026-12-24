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
        // Prime the *unmodified* source cache once. External-image GLSL
        // is not supported by this WebGL2 backend; log real failures, and
        // distinguish them from errors in the supported 2D draws.
        (void)ProgramCache::getInstance();
        unsigned primeErrors=0;
        for(GLenum error;(error=glGetError())!=GL_NO_ERROR;){
            if(++primeErrors>16||(error!=GL_INVALID_VALUE&&error!=GL_INVALID_OPERATION))return 0x210000|error;
        }
        Mesh base(Mesh::TRIANGLE_STRIP,4,2);
        auto pos=base.getPositionArray<vec2>();
        Mesh layer(Mesh::TRIANGLE_STRIP,4,2,2);
        auto xy=layer.getPositionArray<vec2>(),uv=layer.getTexCoordArray<vec2>();
        uv[0]=vec2(0,0);uv[1]=vec2(1,0);uv[2]=vec2(0,1);uv[3]=vec2(1,1);
        // Source GraphicBuffer -> original public EGLImage -> original
        // encoder rcBindTexture. No fabricated image handle or pixel data.
        sp<GraphicBuffer> imageBuffer=new GraphicBuffer(4,2,HAL_PIXEL_FORMAT_RGBA_8888,1,
            uint64_t(GRALLOC_USAGE_SW_WRITE_OFTEN|GRALLOC_USAGE_HW_TEXTURE),"APKC original image");
        if(imageBuffer==nullptr||imageBuffer->initCheck()!=NO_ERROR||imageBuffer->getStride()!=4)return 0x211000;
        auto updateImage=[&](bool second)->bool{
            void* ptr=nullptr;
            if(imageBuffer->lock(GRALLOC_USAGE_SW_WRITE_OFTEN,&ptr)||!ptr)return false;
            const unsigned char initial[2][4]={{0,128,0,128},{0,0,128,128}};
            const unsigned char updated[2][4]={{128,0,128,128},{0,128,128,128}};
            for(int y=0;y<2;y++)for(int x=0;x<4;x++)
                memcpy((unsigned char*)ptr+(y*4+x)*4,second?updated[x>=2]:initial[x>=2],4);
            return imageBuffer->unlock()==NO_ERROR;
        };
        if(!updateImage(false))return 0x212000;
        auto createImage=reinterpret_cast<PFNEGLCREATEIMAGEKHRPROC>(eglGetProcAddress("eglCreateImageKHR"));
        auto destroyImage=reinterpret_cast<PFNEGLDESTROYIMAGEKHRPROC>(eglGetProcAddress("eglDestroyImageKHR"));
        auto bindImage=reinterpret_cast<PFNGLEGLIMAGETARGETTEXTURE2DOESPROC>(eglGetProcAddress("glEGLImageTargetTexture2DOES"));
        if(!createImage||!destroyImage||!bindImage)return 0x213000;
        EGLImageKHR image=createImage(d,EGL_NO_CONTEXT,EGL_NATIVE_BUFFER_ANDROID,
            reinterpret_cast<EGLClientBuffer>(imageBuffer->getNativeBuffer()),nullptr);
        if(image==EGL_NO_IMAGE_KHR)return fail(0x24);
        GLuint tex=0;glGenTextures(1,&tex);glBindTexture(GL_TEXTURE_EXTERNAL_OES,tex);
        bindImage(GL_TEXTURE_EXTERNAL_OES,reinterpret_cast<GLeglImageOES>(image));
        Texture texture(Texture::TEXTURE_EXTERNAL,tex);texture.setDimensions(4,2);texture.setFiltering(false);
        if(glGetError())return 0x215000;
        int observed[3]={-1,-1,-1};
        for(int i=0;i<3;i++){
            if(i==1&&!updateImage(true))return 0x216000;
            // The texture sibling must outlive the EGLImage and the guest
            // GraphicBuffer owner. Third frame uses the last synchronized data.
            if(i==2){
                if(!destroyImage(d,image))return fail(0x25);
                image=EGL_NO_IMAGE_KHR;imageBuffer.clear();
            }
            re.disableScissor();
            re.clearWithColor(0,0,0,1);
            pos[0]=vec2(4+i*4,4);pos[1]=vec2(20+i*4,4);
            pos[2]=vec2(4+i*4,20);pos[3]=vec2(20+i*4,20);
            re.setupFillWithColor(1,0,0,1);re.drawMesh(base);
            xy[0]=vec2(12,12+i*4);xy[1]=vec2(28,12+i*4);
            xy[2]=vec2(12,24+i*4);xy[3]=vec2(28,24+i*4);
            re.setupLayerTexturing(texture);
            re.setupLayerBlending(true,false,255);
            re.drawMesh(layer);
            re.disableTexturing();re.disableBlending();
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
                unsigned char want[4]={0,0,0,255};
                if(x>=4+i*4&&x<20+i*4&&y>=4&&y<20)want[0]=255;
                if(x>=12&&x<28&&y>=12+i*4&&y<24+i*4){
                    want[0]=want[0]?127:0;
                    if(i==0)want[x<20?1:2]=128;
                    else {want[2]=128;if(x<20)want[0]+=128;else want[1]=128;}
                }
                if(memcmp(pixels+(y*W+x)*4,want,4))return 0x220000+(i<<12)+y*W+x;
            }
            if(buffer->unlock()!=NO_ERROR)return 0x130000+i;
            if(consumer->releaseBuffer(item.mSlot,item.mFrameNumber,EGL_NO_DISPLAY,EGL_NO_SYNC_KHR,Fence::NO_FENCE)!=NO_ERROR)return 0x140000+i;
            observed[i]=item.mSlot;
        }
        if(listener->frames!=3||observed[0]==observed[1])return 0x150000;
        glDeleteTextures(1,&tex);if(glGetError())return 0x230000;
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
