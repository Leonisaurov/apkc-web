#include <fmq/EventFlag.h>
#include <atomic>
#include <cstdint>
#include <errno.h>
#include <utils/Errors.h>
using android::hardware::EventFlag;
extern "C" __attribute__((visibility("default"))) int fmq_local() {
    std::atomic<uint32_t> word{0xA5};
    EventFlag* flag=nullptr;
    if (EventFlag::createEventFlag(&word,nullptr)!=android::BAD_VALUE) return 1;
    if (EventFlag::createEventFlag(static_cast<std::atomic<uint32_t>*>(nullptr),&flag)!=android::BAD_VALUE || flag) return 2;
    if (EventFlag::createEventFlag(&word,&flag)!=android::NO_ERROR || !flag) return 3;
    if (flag->wake(0)!=android::NO_ERROR || word.load()!=0xA5) return 4;
    // Existing deferred wake: real atomic operation; no futex syscall needed.
    if (flag->wake(0x05)!=android::NO_ERROR || word.load()!=0xA5) return 5;
    uint32_t state=0xFFFFFFFF;
    if (flag->wait(0,&state)!=android::BAD_VALUE || state!=0xFFFFFFFF) return 6;
    if (flag->wait(1,nullptr)!=android::BAD_VALUE || word.load()!=0xA5) return 7;
    if (flag->wait(0x05,&state)!=android::NO_ERROR || state!=0x05 || word.load()!=0xA0) return 8;
    if (flag->wait(0x20,&state)!=android::NO_ERROR || state!=0x20 || word.load()!=0x80) return 9;
    if (flag->wait(0x80,&state)!=android::NO_ERROR || state!=0x80 || word.load()!=0) return 10;
    if (EventFlag::deleteEventFlag(&flag)!=android::NO_ERROR || flag) return 11;
    if (EventFlag::deleteEventFlag(&flag)!=android::BAD_VALUE) return 12;
    return 0;
}
extern "C" __attribute__((visibility("default"))) int fmq_futex() {
    std::atomic<uint32_t> word{0};
    EventFlag* flag=nullptr;
    if(EventFlag::createEventFlag(&word,&flag)!=android::NO_ERROR || !flag)return 21;
    // This path must execute original Bionic syscall(__NR_futex,...).
    auto status=flag->wake(0x40);
    uint32_t state=0;
    auto wait=flag->wait(0x40,&state);
    auto destroy=EventFlag::deleteEventFlag(&flag);
    if(status!=android::NO_ERROR)return 22;
    if(wait!=android::NO_ERROR||state!=0x40||word.load()!=0)return 23;
    if(destroy!=android::NO_ERROR||flag)return 24;
    return 0;
}

extern "C" __attribute__((visibility("default"))) int fmq_timeout() {
    std::atomic<uint32_t> word{0};
    EventFlag* flag=nullptr;
    if(EventFlag::createEventFlag(&word,&flag)!=android::NO_ERROR || !flag)return 31;
    uint32_t state=0xFFFFFFFF;
    auto result=flag->wait(0x20,&state,1000000,false);
    auto destroy=EventFlag::deleteEventFlag(&flag);
    if(result!=-ETIMEDOUT||state!=0||word.load()!=0)return 32;
    if(destroy!=android::NO_ERROR||flag)return 33;
    return 0;
}
