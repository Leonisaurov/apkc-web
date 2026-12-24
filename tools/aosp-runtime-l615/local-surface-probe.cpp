// Exercise real libgui local producer and consumer, without graphics allocation.
#include <gui/BufferQueue.h>
#include <gui/BufferItem.h>
#include <gui/IConsumerListener.h>
#include <gui/Surface.h>
#include <system/window.h>
#include <ui/Fence.h>
#include <utils/StrongPointer.h>
using namespace android;
class Listener final: public BnConsumerListener {
public:
    unsigned frames=0,releases=0,sideband=0;
    void onFrameAvailable(const BufferItem&) override {++frames;}
    void onFrameReplaced(const BufferItem&) override {++frames;}
    void onBuffersReleased() override {++releases;}
    void onSidebandStreamChanged() override {++sideband;}
};
extern "C" __attribute__((visibility("default"))) unsigned long queue_live() {
    sp<IGraphicBufferProducer> producer;
    sp<IGraphicBufferConsumer> consumer;
    BufferQueue::createBufferQueue(&producer,&consumer);
    if(producer==nullptr||consumer==nullptr)return 0x10000;
    if(consumer->setDefaultBufferSize(64,32)!=NO_ERROR)return 0x20000;
    if(consumer->setDefaultBufferFormat(HAL_PIXEL_FORMAT_RGBA_8888)!=NO_ERROR)return 0x30000;
    if(consumer->setMaxAcquiredBufferCount(1)!=NO_ERROR)return 0x40000;
    if(producer->setMaxDequeuedBufferCount(2)!=NO_ERROR)return 0x50000;
    if(producer->setAsyncMode(false)!=NO_ERROR)return 0x60000;
    int width=0,height=0,format=0;
    if(producer->query(NATIVE_WINDOW_WIDTH,&width)||producer->query(NATIVE_WINDOW_HEIGHT,&height)||producer->query(NATIVE_WINDOW_FORMAT,&format)||width!=64||height!=32||format!=HAL_PIXEL_FORMAT_RGBA_8888)return 0x70000;
    sp<Listener> listener=new Listener;
    if(consumer->consumerConnect(listener,false)!=NO_ERROR)return 0x80000;
    sp<Surface> surface=new Surface(producer,false);
    ANativeWindow* w=surface.get();
    if(!w||w->common.magic!=ANDROID_NATIVE_WINDOW_MAGIC||!w->query||!w->dequeueBuffer||!w->queueBuffer)return 0x90000;
    if(native_window_api_connect(w,NATIVE_WINDOW_API_EGL)!=NO_ERROR)return 0xa0000;
    if(w->query(w,NATIVE_WINDOW_WIDTH,&width)||w->query(w,NATIVE_WINDOW_HEIGHT,&height)||width!=64||height!=32)return 0xb0000;
    BufferItem item;
    if(consumer->acquireBuffer(&item,0,0)!=IGraphicBufferConsumer::NO_BUFFER_AVAILABLE)return 0xc0000;
    if(listener->frames!=0)return 0xd0000;
    if(native_window_api_disconnect(w,NATIVE_WINDOW_API_EGL)!=NO_ERROR)return 0xe0000;
    if(consumer->consumerDisconnect()!=NO_ERROR)return 0xf0000;
    return 0;
}
