extern int public_answer(void);
static volatile int answer;
static long syscall6(long n,long a,long b,long c,long d,long e,long f){
 register long x8 asm("x8")=n;
 register long x0 asm("x0")=a;register long x1 asm("x1")=b;register long x2 asm("x2")=c;
 register long x3 asm("x3")=d;register long x4 asm("x4")=e;register long x5 asm("x5")=f;
 asm volatile("svc #0":"+r"(x0):"r"(x8),"r"(x1),"r"(x2),"r"(x3),"r"(x4),"r"(x5):"memory");
 return x0;
}
__attribute__((constructor)) static void init_consumer(void){answer=public_answer()+2;}
__attribute__((visibility("default"))) int JNI_OnLoad(void* vm,void* reserved){return answer==41?0x00010006:-1;}
__attribute__((visibility("default"))) int Java_apkc_N4_probe(void* env,void* cls){
 long base=syscall6(222,0,8192,0,0x22,-1,0); // mmap(PROT_NONE)
 if(base<=0)return -1;
 if(syscall6(226,base,4096,3,0,0,0))return -2; // mprotect(RW)
 volatile int *p=(volatile int*)base; *p=answer+1;
 int value=*p;
 if(syscall6(226,base,4096,1,0,0,0))return -3; // read-only
 if(*p!=value)return -4;
 if(syscall6(215,base,8192,0,0,0,0))return -5;
 return value;
}
