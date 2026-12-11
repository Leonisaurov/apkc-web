// Android AArch64 freestanding shared library, no libc imports.
typedef unsigned long u64;
static const volatile unsigned char payload[65UL*1024*1024] = {[0]=11,[65UL*1024*1024-1]=19};
static volatile unsigned char bss[2UL*1024*1024];
static volatile unsigned int marker;
__attribute__((constructor)) static void init(void) {
    marker = (unsigned int)payload[0] + payload[sizeof(payload)-1] + bss[sizeof(bss)-1];
    bss[sizeof(bss)-1] = 7;
}
__attribute__((visibility("default"))) int JNI_OnLoad(void *vm, void *reserved) {
    if (!vm || reserved || marker != 30 || bss[sizeof(bss)-1] != 7) return -1;
    marker += 5;
    return 0x00010006;
}
__attribute__((visibility("default"))) u64 Java_apkc_Large_probe(void) { return marker + bss[sizeof(bss)-1]; }
