// SPDX-License-Identifier: Apache-2.0
// Real HIDL calls to the Android guest's existing hwservicemanager and allocator.
// No replacement service and no mocked reply.
#include <android/hidl/manager/1.0/IServiceManager.h>
#include <android/hardware/graphics/allocator/2.0/IAllocator.h>
#include <hidl/ServiceManagement.h>
#include <hidl/HidlTransportSupport.h>
#include <dlfcn.h>
#include <unistd.h>
#include <cstdio>
#include <cstring>
#include <string>
#include <vector>
#include <algorithm>
using android::sp;
using android::hardware::hidl_string;
using android::hardware::hidl_vec;
using android::hidl::manager::V1_0::IServiceManager;
using android::hidl::base::V1_0::IBase;
using android::hidl::base::V1_0::DebugInfo;
using android::hardware::graphics::allocator::V2_0::IAllocator;
static bool provider(const char* name, const void* sym,const char* prefix) {
 Dl_info info{};
 if(!dladdr(sym,&info)||!info.dli_fname)return false;
 printf("PROVIDER %s %s\n",name,info.dli_fname);
 return std::string(info.dli_fname)==std::string(prefix)+"/"+name;
}
int main(int argc,char**argv) {
 setvbuf(stdout,nullptr,_IONBF,0);
 if(argc!=2)return 1;
 printf("GUEST_PID %d\n",getpid());
 if(!provider("android.hidl.manager@1.0.so",&IServiceManager::descriptor,argv[1]) ||
    !provider("android.hardware.graphics.allocator@2.0.so",&IAllocator::descriptor,argv[1]) ||
    !provider("libhidltransport.so",reinterpret_cast<const void*>(&android::hardware::defaultServiceManager),argv[1]))return 2;
 auto mgr=android::hardware::defaultServiceManager();
 if(mgr==nullptr||!mgr->isRemote())return 3;
 if(!mgr->ping().isOk())return 4;
 bool md=false;
 auto descriptor=mgr->interfaceDescriptor([&](const hidl_string& s){
   printf("MANAGER_DESCRIPTOR %s\n",s.c_str());md=!strcmp(s.c_str(),IServiceManager::descriptor);
 });
 if(!descriptor.isOk()||!md)return 5;
 std::vector<std::string> services;
 auto list=mgr->list([&](const hidl_vec<hidl_string>& names){
   for(const auto& n:names)services.emplace_back(n.c_str());
 });
 if(!list.isOk()||services.empty())return 6;
 std::sort(services.begin(),services.end());
 for(const auto& n:services)printf("SERVICE %s\n",n.c_str());
 printf("SERVICE_COUNT %zu\n",services.size());
 auto transport=mgr->getTransport(IAllocator::descriptor,"default");
 if(!transport.isOk())return 7;
 printf("ALLOCATOR_TRANSPORT %d\n",static_cast<int>(static_cast<IServiceManager::Transport>(transport)));
 if(static_cast<IServiceManager::Transport>(transport)!=IServiceManager::Transport::HWBINDER)return 8;
 auto instances=mgr->listByInterface(IAllocator::descriptor,[&](const hidl_vec<hidl_string>& names){
   for(const auto& n:names)printf("ALLOCATOR_INSTANCE %s\n",n.c_str());
 });
 if(!instances.isOk())return 9;
 auto raw=mgr->get(IAllocator::descriptor,"default");
 if(!raw.isOk())return 10;
 sp<IBase> base=raw;
 if(base==nullptr||!base->isRemote())return 11;
 auto typed=IAllocator::castFrom(base);
 if(!typed.isOk())return 12;
 sp<IAllocator> allocator=typed;
 if(allocator==nullptr||!allocator->isRemote()||!allocator->ping().isOk())return 13;
 bool ad=false;
 auto dr=allocator->interfaceDescriptor([&](const hidl_string& s){
   printf("ALLOCATOR_DESCRIPTOR %s\n",s.c_str());ad=!strcmp(s.c_str(),IAllocator::descriptor);
 });
 if(!dr.isOk()||!ad)return 14;
 bool debug=false;
 auto info=allocator->getDebugInfo([&](const DebugInfo& i){
   printf("ALLOCATOR_DEBUG_PID %d ARCH %d\n",i.pid,static_cast<int>(i.arch));
   debug=true;
 });
 if(!info.isOk()||!debug)return 15;
 bool dumped=false;
 auto dump=allocator->dumpDebugInfo([&](const hidl_string& s){
   printf("ALLOCATOR_DUMP_BYTES %zu\n",s.size());dumped=true;
 });
 if(!dump.isOk()||!dumped)return 16;
 // Kernel-provided maps while all references are still live. Host checks exact paths.
 FILE* f=fopen("/proc/self/maps","r");
 if(!f)return 17;
 char line[2048];
 while(fgets(line,sizeof(line),f))printf("MAP %s",line);
 fclose(f);
 puts("HIDL_REMOTE_PASS");
 return 0;
}
