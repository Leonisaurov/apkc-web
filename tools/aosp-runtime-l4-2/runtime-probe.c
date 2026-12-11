#include <stdlib.h>
#include <stdio.h>
#include <string.h>
#include <stdint.h>
#include <errno.h>
#include <unistd.h>
#include <pthread.h>
#include <dlfcn.h>
#ifdef ALLOCATOR_ONLY
extern void* je_malloc(size_t);
extern void* je_calloc(size_t,size_t);
extern void* je_realloc(void*,size_t);
extern void je_free(void*);
extern int je_posix_memalign(void**,size_t,size_t);
#define M je_malloc
#define C je_calloc
#define R je_realloc
#define F je_free
#define P je_posix_memalign
#else
#define M malloc
#define C calloc
#define R realloc
#define F free
#define P posix_memalign
#endif
static int alloc_suite(void){
  size_t sizes[]={0,1,7,8,15,16,31,32,63,64,127,255,256,1023,4096,8193,65536,1048576};
  for(unsigned j=0;j<sizeof(sizes)/sizeof(sizes[0]);j++){
    size_t n=sizes[j];unsigned char *p=M(n);if(!p)return 1;
    for(size_t i=0;i<n;i++)p[i]=(unsigned char)(i*31+j);
    unsigned char *q=R(p,n+17);if(!q)return 2;
    for(size_t i=0;i<n;i++)if(q[i]!=(unsigned char)(i*31+j))return 3;
    F(q);
    q=C(n+1,1);if(!q)return 4;
    for(size_t i=0;i<n+1;i++)if(q[i])return 5;
    F(q);
  }
  for(size_t a=8;a<=4096;a*=2){
    void *p=0;if(P(&p,a,137)||!p||((uintptr_t)p&(a-1)))return 6;
    memset(p,0x5a,137);F(p);
  }
  volatile size_t big=SIZE_MAX;errno=0;
  if(C(big,2)!=NULL)return 7;
  if(errno!=ENOMEM)return 8;
  return 0;
}
static void *threadfn(void *p){int r=alloc_suite();return (void*)(uintptr_t)(r+1);}
int main(int argc,char **argv){
  int r=alloc_suite();if(r){fprintf(stderr,"alloc suite error %d\n",r);return r;}
  pthread_t t[2];for(int i=0;i<2;i++)if(pthread_create(&t[i],0,threadfn,0))return 9;
  for(int i=0;i<2;i++){void *v=0;if(pthread_join(t[i],&v)||v!=(void*)1)return 10;}
  puts("18 allocation sizes, 10 alignments, overflow, two pthread workers PASS");
#ifndef ALLOCATOR_ONLY
  Dl_info d;if(!dladdr((void*)malloc,&d)||!d.dli_fname)return 11;
  fprintf(stderr,"malloc provider=%s\n",d.dli_fname);
  if(argc==2&&!strstr(d.dli_fname,argv[1]))return 12;
  int f[2];if(pipe(f))return 13;
  char b=0;if(write(f[1],"Q",1)!=1||read(f[0],&b,1)!=1||b!='Q')return 14;
  close(f[0]);close(f[1]);errno=0;if(read(-1,&b,1)!=-1||errno!=EBADF)return 15;
  puts("pipe, errno, startup, pthreads PASS");
#endif
  return 0;
}