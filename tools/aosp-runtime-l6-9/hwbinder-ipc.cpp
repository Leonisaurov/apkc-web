// SPDX-License-Identifier: Apache-2.0
// Diagnostic endpoint: real Oreo libhwbinder and real isolated BinderFS.
// Not a hardware service, hwservicemanager, or a substitute for HIDL discovery.
#include <hwbinder/Binder.h>
#include <hwbinder/Parcel.h>
#include <hwbinder/IPCThreadState.h>
#include <hwbinder/ProcessState.h>
#include <utils/StrongPointer.h>
#include <dlfcn.h>
#include <unistd.h>
#include <cstdio>
#include <cstring>
#include <initializer_list>
using namespace android;
using namespace android::hardware;
// HIDL generated transaction IDs start at 1; HWBinder does not expose Java Binder's enum.
static constexpr uint32_t kTransaction = 1;
class Echo final : public BHwBinder {
 public:
 explicit Echo(bool local):local_(local){}
 protected:
 status_t onTransact(uint32_t code,const Parcel& in,Parcel* out,uint32_t flags,TransactCallback callback) override {
  if(code!=kTransaction)return BHwBinder::onTransact(code,in,out,flags,callback);
  if(!out)return BAD_VALUE;
  int32_t n=0;
  if(in.readInt32(&n)!=NO_ERROR || n < -10000000 || n > 10000000)return BAD_VALUE;
  int32_t caller=local_ ? getpid() : IPCThreadState::self()->getCallingPid();
  if(caller<=0 || (!local_ && caller==getpid()))return BAD_VALUE;
  if(!local_){printf("SERVER pid=%d caller=%d request=%d\n",getpid(),caller,n);fflush(stdout);}
  status_t rc=out->writeInt32(n+1);
  if(rc!=NO_ERROR)return rc;
  rc=out->writeInt32(getpid());
  if(rc==NO_ERROR && callback)callback(*out);
  return rc;
 }
 private:
 bool local_;
};
int main(int argc,char**argv){
 if(argc!=2)return 1;
 void*h=dlopen("libhwbinder.so",RTLD_NOW);
 if(!h){fprintf(stderr,"dlopen: %s\n",dlerror());return 2;}
 void*sym=dlsym(h,"_ZN7android8hardware12ProcessState4selfEv");
 Dl_info info{};
 if(!sym||!dladdr(sym,&info)||!info.dli_fname||strcmp(info.dli_fname,"/system/lib64/libhwbinder.so"))return 3;
 if(!strcmp(argv[1],"local")){
  sp<BHwBinder> local=new Echo(true);
  Parcel in,out;
  if(in.writeInt32(41)!=NO_ERROR)return 11;
  if(local->transact(kTransaction,in,&out)!=NO_ERROR)return 12;
  int32_t value=0,pid=0;
  if(out.readInt32(&value)!=NO_ERROR||out.readInt32(&pid)!=NO_ERROR||value!=42||pid!=getpid())return 13;
  puts("BHwBinder local transaction PASS");return 0;
 }
 printf("PROVIDER %s pid=%d\n",info.dli_fname,getpid());fflush(stdout);
 sp<ProcessState> state=ProcessState::self();
 if(!strcmp(argv[1],"server")){
  sp<BHwBinder> server=new Echo(false);
  IPCThreadState::self()->setTheContextObject(server);
  if(!state->becomeContextManager(nullptr,nullptr))return 4;
  puts("READY");fflush(stdout);
  IPCThreadState::self()->joinThreadPool(true);
  return 5;
 }
 if(strcmp(argv[1],"client"))return 6;
 sp<IBinder> remote=state->getStrongProxyForHandle(0);
 if(remote==nullptr||remote->localBinder()!=nullptr||remote->remoteBinder()==nullptr)return 7;
 for(int n: {0,41,1234567,-19}){
  Parcel in,out;
  if(in.writeInt32(n)!=NO_ERROR)return 8;
  status_t rc=remote->transact(kTransaction,in,&out);
  if(rc!=NO_ERROR){fprintf(stderr,"TRANSACT status=%d\n",rc);return 9;}
  int32_t value=0,pid=0;
  if(out.readInt32(&value)!=NO_ERROR||out.readInt32(&pid)!=NO_ERROR||value!=n+1||pid<=0||pid==getpid())return 10;
  printf("CLIENT pid=%d server=%d request=%d reply=%d\n",getpid(),pid,n,value);
 }
 return 0;
}
