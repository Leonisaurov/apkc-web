/* AArch64 Android API26: use the compiler's actual emulated TLS ABI. */
typedef unsigned long u64;
extern void *malloc(u64);
extern void *calloc(u64,u64);
extern void *realloc(void*,u64);
extern void free(void*);
extern int *__errno(void);
static __thread u64 counter __attribute__((aligned(64))) = 40;
static __thread unsigned char zeroes[32];
static int initialized;
__attribute__((constructor)) static void initialize(void) {
    if (counter == 40 && zeroes[0] == 0 && ((u64)&counter & 63) == 0) {
        counter++;
        zeroes[0]=1;
        initialized=1;
    }
}
int JNI_OnLoad(void *vm, void *reserved) { (void)vm;(void)reserved;return initialized ? 0x10006 : -1; }
int Java_apkc_N6_probe(void *env, void *obj) {
    (void)env;(void)obj;
    u64 r;
    u64 a=0x1379cccc,b=5,c=0x61610000;
    __asm__ volatile("msub %0,%1,%2,%3" : "=r"(r) : "r"(a),"r"(b),"r"(c));
    if (r!=4 || !initialized || zeroes[0]!=1) return -2;
    volatile unsigned char *p=calloc(2,1UL<<20);
    if(!p || p[0] || p[(2UL<<20)-1]) return -3;
    p[0]=17;p[(2UL<<20)-1]=29;
    volatile u64 huge=~0UL;
    if(realloc((void*)p,huge)!=0 || *__errno()!=12 || p[0]!=17 || p[(2UL<<20)-1]!=29) return -4;
    free((void*)p);
    return ++counter;
}
