extern int public_answer(void);
static volatile int answer;
__attribute__((constructor)) static void init_consumer(void){answer=public_answer()+2;}
__attribute__((visibility("default"))) int JNI_OnLoad(void* vm,void* reserved){return answer==41?0x00010006:-1;}
__attribute__((visibility("default"))) int Java_apkc_N2_probe(void* env,void* cls){return answer+1;}
