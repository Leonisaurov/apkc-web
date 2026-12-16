/* Freestanding AArch64 JNI fixture, NDK asset ABI declarations only. */
typedef __SIZE_TYPE__ size_t;
extern void *AAssetManager_fromJava(void *,void *);
extern void *AAssetManager_open(void *,const char *,int);
extern int AAsset_read(void *,void *,size_t);
extern long AAsset_seek64(void *,long,int);
extern long AAsset_getLength64(void *);
extern long AAsset_getRemainingLength64(void *);
extern void AAsset_close(void *);
__attribute__((visibility("default"))) int Java_apkc_N9_probe(void *env,void *cls,void *obj) {
 (void)cls;
 void *mgr=AAssetManager_fromJava(env,obj); if(!mgr) return -1;
 void *a=AAssetManager_open(mgr,"probe.bin",3); if(!a)return -2;
 if(AAsset_getLength64(a)!=6 || AAsset_seek64(a,-1,2)!=5 || AAsset_getRemainingLength64(a)!=1){AAsset_close(a);return -3;}
 unsigned char n=0;
 if(AAsset_read(a,&n,1)!=1 || AAsset_read(a,&n+1,0)!=0){AAsset_close(a);return -4;}
 AAsset_close(a);
 if(AAssetManager_open(mgr,"../classes.dex",0)!=0)return -5;
 return n;
}
