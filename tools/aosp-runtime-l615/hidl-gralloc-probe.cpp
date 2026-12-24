// Original generated HIDL interface calls into original AOSP implementation DSOs.
// Direct local construction deliberately isolates service discovery and Binder IPC.
#include <hardware/gralloc.h>
#include <android/hardware/graphics/allocator/2.0/IAllocator.h>
#include <android/hardware/graphics/mapper/2.0/IMapper.h>
#include <Gralloc0Allocator.h>
#include <Gralloc0Mapper.h>
#include "HostConnection.h"
#include <string.h>
extern "C" gralloc_module_t HMI;
using android::sp;
using android::hardware::hidl_handle;
using android::hardware::hidl_vec;
using android::hardware::graphics::allocator::V2_0::IAllocator;
using android::hardware::graphics::mapper::V2_0::IMapper;
using android::hardware::graphics::mapper::V2_0::Error;
using android::hardware::graphics::mapper::V2_0::BufferDescriptor;
using android::hardware::graphics::common::V1_0::PixelFormat;
using android::hardware::graphics::mapper::V2_0::implementation::Gralloc0Mapper;
using android::hardware::graphics::allocator::V2_0::implementation::Gralloc0Allocator;
extern "C" __attribute__((visibility("default"))) unsigned long goldfish_live(unsigned,unsigned,unsigned,unsigned){
    constexpr unsigned W=16,H=12;
    {
        sp<IMapper> mapper=new Gralloc0Mapper(&HMI.common);
        sp<IAllocator> allocator=new Gralloc0Allocator(&HMI.common);
        if(mapper->isRemote()||allocator->isRemote())return 0x10000;
        IMapper::BufferDescriptorInfo info{};
        info.width=0;info.height=H;info.layerCount=1;info.format=PixelFormat::RGBA_8888;
        info.usage=GRALLOC_USAGE_SW_READ_OFTEN|GRALLOC_USAGE_SW_WRITE_OFTEN|GRALLOC_USAGE_HW_TEXTURE;
        unsigned calls=0;Error status=Error::NONE;BufferDescriptor desc;
        auto invalid=mapper->createDescriptor(info,[&](Error e,const BufferDescriptor& d){++calls;status=e;desc=d;});
        if(!invalid.isOk()||calls!=1||status!=Error::BAD_VALUE||desc.size()!=0)return 0x20000;
        info.width=W;calls=0;
        auto valid=mapper->createDescriptor(info,[&](Error e,const BufferDescriptor& d){++calls;status=e;desc=d;});
        if(!valid.isOk()||calls!=1||status!=Error::NONE||!desc.size())return 0x30000;
        void* imported=nullptr;unsigned importCalls=0;calls=0;status=Error::BAD_VALUE;
        Error importStatus=Error::BAD_BUFFER;bool importedOK=false;
        auto alloc=allocator->allocate(desc,1,[&](Error e,uint32_t stride,const hidl_vec<hidl_handle>& handles){
            ++calls;status=e;
            if(e!=Error::NONE||stride!=W||handles.size()!=1||!handles[0].getNativeHandle())return;
            auto result=mapper->importBuffer(handles[0],[&](Error err,void* b){++importCalls;importStatus=err;imported=b;});
            importedOK=result.isOk();
        });
        if(!alloc.isOk()||calls!=1||status!=Error::NONE||importCalls!=1||!importedOK||importStatus!=Error::NONE||!imported)return 0x40000|unsigned(importStatus);
        // The original allocator has now freed the raw handle. Only the
        // independently cloned and imported mapper handle remains live.
        IMapper::Rect rect{0,0,W,H};hidl_handle noFence;
        void* address=nullptr;calls=0;status=Error::BAD_VALUE;
        auto write=mapper->lock(imported,GRALLOC_USAGE_SW_WRITE_OFTEN,rect,noFence,[&](Error e,void* p){++calls;status=e;address=p;});
        if(!write.isOk()||calls!=1||status!=Error::NONE||!address)return 0x50000|unsigned(status);
        auto* bytes=(unsigned char*)address;
        for(unsigned y=0;y<H;y++)for(unsigned x=0;x<W;x++){
            unsigned char* p=bytes+(y*W+x)*4;p[0]=x*11;p[1]=y*17;p[2]=(x+y)*7;p[3]=255;
        }
        calls=0;status=Error::BAD_VALUE;
        auto unlocked=mapper->unlock(imported,[&](Error e,const hidl_handle& fence){++calls;status=e;if(fence.getNativeHandle())status=Error::BAD_VALUE;});
        if(!unlocked.isOk()||calls!=1||status!=Error::NONE)return 0x60000|unsigned(status);
        address=nullptr;calls=0;status=Error::BAD_VALUE;
        auto read=mapper->lock(imported,GRALLOC_USAGE_SW_READ_OFTEN,rect,noFence,[&](Error e,void* p){++calls;status=e;address=p;});
        if(!read.isOk()||calls!=1||status!=Error::NONE||!address)return 0x70000|unsigned(status);
        bytes=(unsigned char*)address;
        for(unsigned y=0;y<H;y++)for(unsigned x=0;x<W;x++){
            auto p=bytes+(y*W+x)*4;if(p[0]!=x*11||p[1]!=y*17||p[2]!=(x+y)*7||p[3]!=255)return 0x80000+y*W+x;
        }
        calls=0;status=Error::BAD_VALUE;
        auto unlocked2=mapper->unlock(imported,[&](Error e,const hidl_handle& fence){++calls;status=e;if(fence.getNativeHandle())status=Error::BAD_VALUE;});
        if(!unlocked2.isOk()||calls!=1||status!=Error::NONE)return 0x90000;
        auto freed=mapper->freeBuffer(imported);if(!freed.isOk()||static_cast<Error>(freed)!=Error::NONE)return 0xa0000;
        auto again=mapper->freeBuffer(imported);if(!again.isOk()||static_cast<Error>(again)!=Error::BAD_BUFFER)return 0xb0000;
    }
    HostConnection::exit();
    return 0;
}
