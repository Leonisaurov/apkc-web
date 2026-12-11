/* Native ELF TLS (not __emutls) for Android API29+. */
typedef unsigned long u64;
static __thread u64 counter __attribute__((aligned(64)))=40;
static __thread unsigned char zeroes[32];
static int ready;
__attribute__((constructor)) static void init(void){ready=counter==40 && zeroes[1]==0 && ((u64)&counter&63)==0;}
int JNI_OnLoad(void *vm,void *res){(void)vm;(void)res;return ready?0x10006:-1;}
u64 n7_tls_probe(void){if(!ready)return 0;return ++counter + ++zeroes[1];}
u64 n7_tls_address(void){return (u64)&counter;}
u64 n7_tls_zeroaddr(void){return (u64)&zeroes[0];}
