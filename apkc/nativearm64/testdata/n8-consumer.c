typedef unsigned char u8;
extern void n8_vectors(u8*,const u8*,const u8*);
static const u8 a[16]={128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143};
static const u8 b[16]={16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31};
static const u8 expected[512]={
#include "n8-expected.inc"
};
int JNI_OnLoad(void *vm,void *r){(void)vm;(void)r;return 0x10006;}
int Java_apkc_N8_probe(void*env,void*obj){(void)env;(void)obj;u8 out[512];n8_vectors(out,a,b);for(unsigned i=0;i<sizeof(out);i++){if(out[i]!=expected[i])return -(int)(i+1);}return 42;}
