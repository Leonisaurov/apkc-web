/* AArch64 freestanding pthread ABI fixture. No host callbacks or simulated results. */
typedef unsigned long u64;
typedef unsigned int u32;
extern int pthread_create(u64 *, const void *, void *(*)(void *), void *);
extern int pthread_join(u64, void **);
extern int pthread_detach(u64);
extern u64 pthread_self(void);
extern int pthread_equal(u64,u64);
extern int pthread_key_create(u32 *, void (*)(void *));
extern int pthread_key_delete(u32);
extern int pthread_setspecific(u32, const void *);
extern void *pthread_getspecific(u32);
extern int pthread_mutex_init(void *, const void *);
extern int pthread_mutex_lock(void *);
extern int pthread_mutex_unlock(void *);
extern int pthread_mutex_trylock(void *);
extern int pthread_mutex_destroy(void *);
extern int pthread_cond_init(void *,const void *);
extern int pthread_cond_wait(void *,void *);
extern int pthread_cond_signal(void *);
extern int pthread_cond_destroy(void *);
extern int sched_yield(void);
extern int *__errno(void);
static u64 mutex[8], condition[8];
static volatile u64 stage, seen, shared, stacks[2], selves[2], tls[2], detached_done;
static u32 key;
static u64 mainid;
static long futex(volatile u32 *p,u64 op,u64 v) {
 register u64 x0 __asm__("x0")=(u64)p;
 register u64 x1 __asm__("x1")=op;
 register u64 x2 __asm__("x2")=v;
 register u64 x3 __asm__("x3")=0;
 register u64 x8 __asm__("x8")=98;
 __asm__ volatile("svc #0":"+r"(x0):"r"(x1),"r"(x2),"r"(x3),"r"(x8):"memory");return (long)x0;
}
static volatile u32 futexword, futexready;
static void *wait_futex(void *p) {
 (void)p;futexready=1;
 long n=futex(&futexword,128,0);
 return (void *)(u64)(n==0 && futexword==1 ? 42 : 99);
}
static void *wake_futex(void *p) {
 (void)p;while(!futexready)sched_yield();futexword=1;return (void *)futex(&futexword,129,1);
}
static void *worker(void *p) {
 u64 n=(u64)p;volatile u64 local=n+100;
 stacks[n]=(u64)&local;selves[n]=pthread_self();
 if(pthread_equal(selves[n],mainid)||pthread_getspecific(key)!=0)return (void *)90;
 if(pthread_setspecific(key,(void *)(n+11)))return (void *)91;
 int *error=__errno();tls[n]=(u64)error;*error=(int)(n+40);
 if(pthread_mutex_lock(mutex))return (void *)92;
 if(n==0){stage=1;while(stage!=2){if(pthread_cond_wait(condition,mutex))return (void *)93;}}
 else {while(stage!=1){pthread_mutex_unlock(mutex);sched_yield();if(pthread_mutex_lock(mutex))return (void *)94;}stage=2;if(pthread_cond_signal(condition))return (void *)95;}
 for(int i=0;i<16;i++){u64 v=shared;sched_yield();shared=v+1;}
 if(pthread_mutex_unlock(mutex))return (void *)96;
 if(pthread_getspecific(key)!=(void *)(n+11)||*error!=(int)(n+40)||local!=n+100)return (void *)97;
 seen |= 1UL<<n;
 return (void *)(n+20);
}
static void *detached_worker(void *p){(void)p;detached_done=1;return (void *)17;}
__attribute__((visibility("default"))) u64 n10_probe(void) {
 u64 a=0,b=0,d=0;void *ra=0,*rb=0;
 mainid=pthread_self(); *__errno()=7;
 if(pthread_mutex_init(mutex,0)||pthread_cond_init(condition,0)||pthread_key_create(&key,0)||pthread_setspecific(key,(void *)88))return 1;
 if(pthread_create(&a,0,worker,0)||pthread_create(&b,0,worker,(void *)1)||a==b||a==mainid||b==mainid)return 2;
 if(pthread_join(a,&ra)||pthread_join(b,&rb))return 3;
 if(ra!=(void *)20||rb!=(void *)21||seen!=3||shared!=32||stacks[0]==stacks[1]||tls[0]==tls[1]||selves[0]!=a||selves[1]!=b)return 4;
 if(pthread_getspecific(key)!=(void *)88||*__errno()!=7||pthread_key_delete(key)||pthread_cond_destroy(condition)||pthread_mutex_destroy(mutex))return 5;
 if(pthread_create(&d,0,detached_worker,0)||pthread_detach(d))return 6;
 while(!detached_done)sched_yield();sched_yield();
 if(pthread_create(&a,0,wait_futex,0)||pthread_create(&b,0,wake_futex,0)||pthread_join(a,&ra)||pthread_join(b,&rb))return 7;
 if(ra!=(void *)42||rb!=(void *)1)return 8;
 return 42;
}
__attribute__((visibility("default"))) u64 n10_child(void *p) { (void)p; return 42; }
__attribute__((visibility("default"))) u64 n10_infinite(void *p) { (void)p;for(;;) __asm__ volatile("nop"); }
__attribute__((visibility("default"))) u64 n10_futex_waiter(void *p) {return (u64)futex(p,128,0);}
__attribute__((visibility("default"))) u64 n10_mutex_worker(void *p) {if(pthread_mutex_lock(p)||pthread_mutex_unlock(p))return 99;return 42;}

/* Real guest ABI stress: leave all 8192 objects live, but at most one held. */
static u64 many_mutexes[8192][5];
__attribute__((visibility("default"))) u64 n10_mutex_lifecycle(void) {
 for (u32 i=0;i<8192;i++) {
  u32 kind=i%3;
  if(pthread_mutex_init(many_mutexes[i],&kind))return 100+i;
 }
 for (u32 i=0;i<8192;i++) {
  void *m=many_mutexes[i];
  if(pthread_mutex_lock(m))return 10000+i;
  if(i%3==1 && (pthread_mutex_trylock(m)||pthread_mutex_unlock(m)))return 20000+i;
  if(pthread_mutex_unlock(m))return 30000+i;
 }
 for (u32 i=0;i<8192;i++) {
  void *m=many_mutexes[i];
  if(pthread_mutex_destroy(m)||pthread_mutex_init(m,0)||pthread_mutex_lock(m)||pthread_mutex_unlock(m)||pthread_mutex_destroy(m))return 40000+i;
 }
 return 42;
}

/* Heap ABI regression across the configured low/high arena boundary. */
extern void *malloc(u64);
extern void *calloc(u64,u64);
extern void *realloc(void *,u64);
extern void free(void *);
__attribute__((visibility("default"))) u64 n10_heap_lifecycle(u64 low) {
 if(low < (16UL<<20))return 1;
 volatile unsigned char *a=malloc(low-(16UL<<20));
 volatile unsigned char *b=malloc(8UL<<20);
 if(!a||!b)return 2;
 a[0]=0x4d;a[low-(16UL<<20)-1]=0xe7;
 free((void*)b);
 b=malloc(16UL<<20);
 if(!b)return 3;
 b[0]=0xa3;b[(16UL<<20)-1]=0x21;
 free((void*)b);
 volatile unsigned char *r=realloc((void*)a,low);
 if(r!=a || r[0]!=0x4d || r[low-(16UL<<20)-1]!=0xe7)return 4;
 volatile unsigned char *p=calloc(96,1);
 if(!p || ((u64)p)>>32==0)return 5;
 for(u64 i=0;i<96;i++)if(p[i]!=0)return 6;
 for(u64 i=0;i<96;i++)p[i]=(unsigned char)(i^0x4d);
 volatile unsigned char *q=realloc((void*)p,1UL<<20);
 if(q!=p)return 7;
 for(u64 i=0;i<96;i++)if(q[i]!=(unsigned char)(i^0x4d))return 8;
 if(malloc(1)!=0 || *__errno()!=12)return 9;
 free((void*)q);free((void*)r);
 return 42;
}
