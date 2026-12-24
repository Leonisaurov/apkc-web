// Diagnostic-only, in-process HIDL service discovery for the two actual
// AOSP graphics HAL implementations. No GraphicBuffer/EGL methods replaced.
#include <hardware/gralloc.h>
#include <Gralloc0Mapper.h>
#include <Gralloc0Allocator.h>
#include <string>
extern "C" gralloc_module_t HMI;
using android::sp;
using android::hardware::graphics::mapper::V2_0::IMapper;
using android::hardware::graphics::allocator::V2_0::IAllocator;
using android::hardware::graphics::mapper::V2_0::implementation::Gralloc0Mapper;
using android::hardware::graphics::allocator::V2_0::implementation::Gralloc0Allocator;
static unsigned mapperCalls=0,allocatorCalls=0;
extern "C" __attribute__((visibility("default"))) sp<IMapper> apkc_local_mapper(const std::string& name,bool){
    if(name!="default")return nullptr;
    ++mapperCalls;return sp<IMapper>(new Gralloc0Mapper(&HMI.common));
}
extern "C" __attribute__((visibility("default"))) sp<IAllocator> apkc_local_allocator(const std::string& name,bool){
    if(name!="default")return nullptr;
    ++allocatorCalls;return sp<IAllocator>(new Gralloc0Allocator(&HMI.common));
}
extern "C" __attribute__((visibility("default"))) unsigned apkc_service_calls(){return (mapperCalls<<16)|allocatorCalls;}
