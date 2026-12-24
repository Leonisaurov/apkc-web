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
    constexpr int W=64,H=64;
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
        const char* vertex="attribute vec2 position; attribute vec2 texcoord; uniform mat4 mvp; varying vec2 uv; void main(){ uv=texcoord; gl_Position=mvp*vec4(position,0.0,1.0); }";
        const char* fragment="precision mediump float; varying vec2 uv; uniform sampler2D tex; uniform vec4 tint; void main(){ gl_FragColor=texture2D(tex,uv)*tint; }";
        auto shader=[](GLenum kind,const char* code)->GLuint{
        GLuint sh=glCreateShader(kind);if(!sh)return 0;
        glShaderSource(sh,1,&code,nullptr);glCompileShader(sh);
        GLint ok=0;glGetShaderiv(sh,GL_COMPILE_STATUS,&ok);return ok?sh:0;
        };
        GLuint vs=shader(GL_VERTEX_SHADER,vertex),fs=shader(GL_FRAGMENT_SHADER,fragment);
        if(!vs||!fs)return 0x130000;
        GLuint pr=glCreateProgram();if(!pr)return 0x140000;
        glAttachShader(pr,vs);glAttachShader(pr,fs);glLinkProgram(pr);
        GLint linked=0;glGetProgramiv(pr,GL_LINK_STATUS,&linked);if(!linked)return 0x150000;
        GLint pos=glGetAttribLocation(pr,"position"),uv=glGetAttribLocation(pr,"texcoord");
        GLint mvp=glGetUniformLocation(pr,"mvp"),tex=glGetUniformLocation(pr,"tex"),tint=glGetUniformLocation(pr,"tint");
        if(pos<0||uv<0||mvp<0||tex<0||tint<0)return 0x160000;
        const GLfloat verts[]={-1,-1,0,0, 1,-1,1,0, 1,1,1,1, -1,1,0,1};
        const GLushort indices[]={0,1,2,0,2,3};
        GLuint buf[2]={};glGenBuffers(2,buf);if(!buf[0]||!buf[1])return 0x170000;
        glBindBuffer(GL_ARRAY_BUFFER,buf[0]);glBufferData(GL_ARRAY_BUFFER,sizeof(verts),verts,GL_STATIC_DRAW);
        glVertexAttribPointer(pos,2,GL_FLOAT,GL_FALSE,16,nullptr);glEnableVertexAttribArray(pos);
        glVertexAttribPointer(uv,2,GL_FLOAT,GL_FALSE,16,(const void*)8);glEnableVertexAttribArray(uv);
        glBindBuffer(GL_ELEMENT_ARRAY_BUFFER,buf[1]);glBufferData(GL_ELEMENT_ARRAY_BUFFER,sizeof(indices),indices,GL_STATIC_DRAW);
        GLuint image=0;glGenTextures(1,&image);if(!image)return 0x170100;
        glActiveTexture(GL_TEXTURE1);glBindTexture(GL_TEXTURE_2D,image);glPixelStorei(GL_UNPACK_ALIGNMENT,1);
        const unsigned char rgba[]={254,0,0,255, 0,255,0,255, 0,0,254,255, 254,255,0,255};
        const unsigned char replacement[]={254,0,254,255};
        glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA,2,2,0,GL_RGBA,GL_UNSIGNED_BYTE,rgba);
        glTexSubImage2D(GL_TEXTURE_2D,0,1,1,1,1,GL_RGBA,GL_UNSIGNED_BYTE,replacement);
        glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_NEAREST);
        glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_NEAREST);
        glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_S,GL_CLAMP_TO_EDGE);
        glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_WRAP_T,GL_CLAMP_TO_EDGE);
        const GLfloat matrix[]={.75f,0,0,0, 0,.75f,0,0, 0,0,1,0, 0,0,0,1};
        glUseProgram(pr);glUniformMatrix4fv(mvp,1,GL_FALSE,matrix);glUniform1i(tex,1);glUniform4f(tint,.5f,1,.5f,1);
        
        const GLfloat tints[4][4]={{.5f,1,.5f,1},{1,.5f,.5f,1},{.5f,.5f,1,1},{1,1,1,1}};
        const unsigned char base[4][3]={{254,0,0},{0,255,0},{0,0,254},{254,0,254}};
        const unsigned char expected[4][4][3]={
            {{127,0,0},{0,255,0},{0,0,127},{127,0,127}},
            {{254,0,0},{0,128,0},{0,0,127},{254,0,127}},
            {{127,0,0},{0,128,0},{0,0,254},{127,0,254}},
            {{254,0,0},{0,255,0},{0,0,254},{254,0,254}}
        };
        int observed[4]={-1,-1,-1,-1};
        for(int i=0;i<4;i++){
            const int width=i<2?64:48,height=i<2?64:32;
            if(i==1 && native_window_set_buffers_dimensions(surface.get(),48,32)!=NO_ERROR)return 0x200000;
            EGLint ew=0,eh=0;
            if(!eglQuerySurface(d,es,EGL_WIDTH,&ew)||!eglQuerySurface(d,es,EGL_HEIGHT,&eh)||ew!=width||eh!=height)return 0x210000+i;
            glUniform4f(tint,tints[i][0],tints[i][1],tints[i][2],tints[i][3]);
            glViewport(0,0,width,height);glClearColor(.0625f,.125f,.25f,1.f);glClear(GL_COLOR_BUFFER_BIT);
            glDrawElements(GL_TRIANGLES,6,GL_UNSIGNED_SHORT,nullptr);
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
            for(int y=0;y<height;y++)for(int x=0;x<width;x++){
                const unsigned char* px=pixels+(y*width+x)*4;
                const unsigned char background[3]={16,32,64};
                const unsigned char* want=background;
                if(x>=width/8&&x<width-width/8&&y>=height/8&&y<height-height/8)want=expected[i][(x>=width/2?1:0)+(y>=height/2?2:0)];
                if(memcmp(px,want,3)||px[3]!=255)return 0x220000+(i<<12)+y*width+x;
            }
            if(buffer->unlock()!=NO_ERROR)return 0x130000+i;
            if(consumer->releaseBuffer(item.mSlot,item.mFrameNumber,EGL_NO_DISPLAY,EGL_NO_SYNC_KHR,Fence::NO_FENCE)!=NO_ERROR)return 0x140000+i;
            observed[i]=item.mSlot;
        }
        if(listener->frames!=4||observed[0]==observed[1])return 0x150000;
        GLenum err=GL_NO_ERROR;
              glDisableVertexAttribArray(pos);glDisableVertexAttribArray(uv);
              glBindBuffer(GL_ARRAY_BUFFER,0);glBindBuffer(GL_ELEMENT_ARRAY_BUFFER,0);glDeleteBuffers(2,buf);
              glBindTexture(GL_TEXTURE_2D,0);glDeleteTextures(1,&image);glActiveTexture(GL_TEXTURE0);
              glUseProgram(0);glDeleteProgram(pr);glDeleteShader(vs);glDeleteShader(fs);
              err=glGetError();if(err!=GL_NO_ERROR)return 0x1d0000|err;

        if(!eglMakeCurrent(d,EGL_NO_SURFACE,EGL_NO_SURFACE,EGL_NO_CONTEXT))return fail(22);
        if(!eglDestroySurface(d,es)||!eglDestroyContext(d,ctx)||!eglTerminate(d))return fail(23);
        for(auto& b:slots)b.clear();
        if(consumer->consumerDisconnect()!=NO_ERROR)return 0x180000;
        surface.clear();producer.clear();consumer.clear();
        if(apkc_service_calls()!=0x10001)return 0x190000;
    }
    HostConnection::exit();return 0;
}
