/* Real ARM64 JNI fixture: repeated relative pointers exercise packed relocations. */
static int values[2] = {19,23};
static int *volatile slots[8] = {&values[0],&values[0],&values[0],&values[0],&values[1],&values[1],&values[1],&values[1]};
static int result;
__attribute__((constructor)) static void verify(void) {
  for (int i=0;i<8;i++) if (slots[i] != &values[i/4]) return;
  result = *slots[0] + *slots[7];
}
__attribute__((visibility("default"))) int JNI_OnLoad(void *vm,void *reserved) { (void)vm;(void)reserved;return result==42?0x10006:0; }
__attribute__((visibility("default"))) int Java_apkc_N5_probe(void *env,void *klass) { (void)env;(void)klass;return result; }
