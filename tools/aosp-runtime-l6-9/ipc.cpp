// Diagnostic endpoint only. Real Android libbinder and real Linux Binder driver.
// SPDX-License-Identifier: Apache-2.0
#include <binder/Binder.h>
#include <binder/Parcel.h>
#include <binder/IPCThreadState.h>
#include <binder/ProcessState.h>
#include <utils/StrongPointer.h>
#include <dlfcn.h>
#include <unistd.h>
#include <cstdio>
#include <cstring>
#include <cstdlib>
#include <initializer_list>
using namespace android;
namespace android { void setTheContextObject(sp<BBinder> obj); }
class Echo final : public BBinder {
protected:
 status_t onTransact(uint32_t code,const Parcel& in,Parcel* out,uint32_t flags) override {
  if(code!=IBinder::FIRST_CALL_TRANSACTION) return BBinder::onTransact(code,in,out,flags);
  int32_t n=0;
  if(in.readInt32(&n)!=NO_ERROR) return BAD_VALUE;
  int32_t caller=IPCThreadState::self()->getCallingPid();
  if(caller<=0 || caller==getpid()) return BAD_VALUE;
  printf("SERVER pid=%d caller=%d request=%d\n",getpid(),caller,n); fflush(stdout);
  status_t rc=out->writeInt32(n+1);
  if(rc!=NO_ERROR)return rc;
  return out->writeInt32(getpid());
 }
};
int main(int argc,char**argv){
 if(argc!=2)return 1;
 void*h=dlopen("libbinder.so",RTLD_NOW);
 if(!h){fprintf(stderr,"dlopen: %s\n",dlerror());return 2;}
 void*sym=dlsym(h,"_ZN7android12ProcessState4selfEv");
 Dl_info info{};
 if(!sym||!dladdr(sym,&info)||!info.dli_fname||strcmp(info.dli_fname,"/system/lib64/libbinder.so"))return 3;
 printf("PROVIDER %s pid=%d\n",info.dli_fname,getpid());fflush(stdout);
 sp<ProcessState> state=ProcessState::self();
 if(!strcmp(argv[1],"server")){
  sp<BBinder> server=new Echo;
  setTheContextObject(server);
  if(!state->becomeContextManager(nullptr,nullptr))return 4;
  puts("READY");fflush(stdout);
  IPCThreadState::self()->joinThreadPool();
  return 5;
 }
 if(strcmp(argv[1],"client"))return 6;
 sp<IBinder> remote=state->getStrongProxyForHandle(0);
 if(remote==nullptr||remote->localBinder()!=nullptr||remote->remoteBinder()==nullptr)return 7;
 for(int n: {0,41,1234567,-19}){
  Parcel in,out;
  if(in.writeInt32(n)!=NO_ERROR)return 8;
  status_t rc=remote->transact(IBinder::FIRST_CALL_TRANSACTION,in,&out);
  if(rc!=NO_ERROR){fprintf(stderr,"TRANSACT status=%d\n",rc);return 9;}
  int32_t value=0,pid=0;
  if(out.readInt32(&value)!=NO_ERROR||out.readInt32(&pid)!=NO_ERROR||value!=n+1||pid<=0||pid==getpid())return 10;
  printf("CLIENT pid=%d server=%d request=%d reply=%d\n",getpid(),pid,n,value);
 }
 return 0;
}
