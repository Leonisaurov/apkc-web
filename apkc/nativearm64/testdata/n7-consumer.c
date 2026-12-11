typedef unsigned char u8;
extern void n7_vectors(u8*,const u8*,const u8*);
static const u8 a[16]={0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15};
static const u8 b[16]={16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31};
static const u8 expected[288]={
#include "n7-expected.inc"
};
int JNI_OnLoad(void *vm,void *r){(void)vm;(void)r;return 0x10006;}
int Java_apkc_N7_probe(void*env,void*obj){(void)env;(void)obj;u8 out[288];n7_vectors(out,a,b);for(unsigned i=0;i<sizeof(out);i++){if(out[i]!=expected[i])return -(int)(i+1);}return 42;}
