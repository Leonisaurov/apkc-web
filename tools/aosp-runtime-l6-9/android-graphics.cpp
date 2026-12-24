// Real Android graphics differential; no mocked window, gralloc or GLES.
// SDK services and vendor graphics drivers remain untouched.
#include <gui/SurfaceComposerClient.h>
#include <gui/Surface.h>
#include <ui/GraphicBuffer.h>
#include <ui/PixelFormat.h>
#include <utils/String8.h>
#include <utils/StrongPointer.h>
#include <hardware/gralloc.h>
#include <EGL/egl.h>
#include <GLES2/gl2.h>
#include <dlfcn.h>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <unistd.h>
using namespace android;
static bool provider(const char*label,void*symbol,const char*prefix,const char*lib){
 Dl_info di{}; if(!dladdr(symbol,&di)||!di.dli_fname)return false;
 printf("PROVIDER %s %s\n",label,di.dli_fname);fflush(stdout);
 char want[512];snprintf(want,sizeof(want),"%s/%s",prefix,lib);
 return !strcmp(di.dli_fname,want);
}
int main(int argc,char**argv){
 if(argc!=2)return 1;
 void*gui=dlopen("libgui.so",RTLD_NOW);void*ui=dlopen("libui.so",RTLD_NOW);
 if(!gui||!ui){fprintf(stderr,"dlopen: %s\n",dlerror());return 2;}
 if(!provider("gui",dlsym(gui,"_ZN7android21SurfaceComposerClientC1Ev"),argv[1],"libgui.so"))return 2;
 if(!provider("ui",dlsym(ui,"_ZNK7android13GraphicBuffer9initCheckEv"),argv[1],"libui.so"))return 3;
 if(!provider("EGL",(void*)&eglInitialize,argv[1],"libEGL.so")||!provider("GLES",(void*)&glClear,argv[1],"libGLESv2.so"))return 4;
 sp<GraphicBuffer> b=new GraphicBuffer(64,64,PIXEL_FORMAT_RGBA_8888,1,GRALLOC_USAGE_SW_WRITE_OFTEN|GRALLOC_USAGE_SW_READ_OFTEN,"apkc-l69");
 status_t s=b->initCheck();printf("GRALLOC init=%d stride=%u\n",s,b->getStride());if(s!=NO_ERROR)return 5;
 void*data=nullptr;if(b->lock(GRALLOC_USAGE_SW_WRITE_OFTEN,&data)!=NO_ERROR||!data)return 6;
 auto*p=(uint32_t*)data;
 for(unsigned y=0;y<64;y++)for(unsigned x=0;x<64;x++)p[y*b->getStride()+x]=0xff000000u|(x<<16)|(y<<8)|(x^y);
 if(b->unlock()!=NO_ERROR)return 7;
 if(b->lock(GRALLOC_USAGE_SW_READ_OFTEN,&data)!=NO_ERROR||!data)return 8;
 p=(uint32_t*)data; unsigned wrong=0;
 for(unsigned y=0;y<64;y++)for(unsigned x=0;x<64;x++)wrong+=p[y*b->getStride()+x]!=(0xff000000u|(x<<16)|(y<<8)|(x^y));
 if(b->unlock()!=NO_ERROR||wrong)return 9;
 puts("GRALLOC verified=4096");
 sp<SurfaceComposerClient> client=new SurfaceComposerClient;
 if(client->initCheck()!=NO_ERROR)return 10;
 sp<SurfaceControl> ctrl=client->createSurface(String8("APKC-L69-RealSurface"),64,64,PIXEL_FORMAT_RGBA_8888,0);
 if(ctrl==nullptr||!ctrl->isValid())return 11;
 SurfaceComposerClient::openGlobalTransaction();
 status_t layer=ctrl->setLayer(1000000),pos=ctrl->setPosition(32,32),show=ctrl->show();
 SurfaceComposerClient::closeGlobalTransaction();
 printf("SURFACE layer=%d position=%d show=%d\n",layer,pos,show);
 if(layer||pos||show)return 12;
 sp<Surface> surface=ctrl->getSurface();if(surface==nullptr)return 13;
 EGLDisplay display=eglGetDisplay(EGL_DEFAULT_DISPLAY);
 EGLint major=0,minor=0;if(display==EGL_NO_DISPLAY||!eglInitialize(display,&major,&minor)){printf("eglInitialize error=%x\n",eglGetError());return 14;}
 EGLint attrs[]={EGL_SURFACE_TYPE,EGL_WINDOW_BIT,EGL_RENDERABLE_TYPE,EGL_OPENGL_ES2_BIT,EGL_RED_SIZE,8,EGL_GREEN_SIZE,8,EGL_BLUE_SIZE,8,EGL_ALPHA_SIZE,8,EGL_NONE};
 EGLConfig config;EGLint n=0;if(!eglChooseConfig(display,attrs,&config,1,&n)||n!=1)return 15;
 EGLint ca[]={EGL_CONTEXT_CLIENT_VERSION,2,EGL_NONE};
 EGLContext ctx=eglCreateContext(display,config,EGL_NO_CONTEXT,ca);if(ctx==EGL_NO_CONTEXT)return 16;
 EGLSurface win=eglCreateWindowSurface(display,config,surface.get(),nullptr);if(win==EGL_NO_SURFACE){printf("eglCreateWindowSurface error=%x\n",eglGetError());return 17;}
 if(!eglMakeCurrent(display,win,win,ctx))return 18;
 const char*renderer=(const char*)glGetString(GL_RENDERER);if(!renderer)return 19;
 printf("RENDERER %s EGL=%d.%d\n",renderer,major,minor);
 glViewport(0,0,64,64);glClearColor(1.0f,0.0f,1.0f,1.0f);glClear(GL_COLOR_BUFFER_BIT);
 unsigned char pix[4]={};glReadPixels(32,32,1,1,GL_RGBA,GL_UNSIGNED_BYTE,pix);glFinish();
 printf("PIXEL %u %u %u %u error=%x\n",pix[0],pix[1],pix[2],pix[3],glGetError());
 if(pix[0]<250||pix[1]>5||pix[2]<250||pix[3]<250)return 20;
 if(!eglSwapBuffers(display,win))return 21;
 puts("FRAME_READY");fflush(stdout);sleep(15);
 eglMakeCurrent(display,EGL_NO_SURFACE,EGL_NO_SURFACE,EGL_NO_CONTEXT);
 eglDestroySurface(display,win);eglDestroyContext(display,ctx);eglTerminate(display);
 return 0;
}
