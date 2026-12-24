extern int n2_test_provider(void);
static volatile int result;
static int marker = 4;
static int * volatile marker_address = &marker;
__attribute__((constructor)) static void init(void) { result = n2_test_provider() + *marker_address; }
__attribute__((visibility("default"))) int JNI_OnLoad(void *vm,void *reserved) { return vm && !reserved && result==42 ? 0x10006 : -1; }
__attribute__((visibility("default"))) int Java_apkc_N2_probe(void) { return result; }
