static volatile int private_value;
__attribute__((constructor)) static void init_private(void){private_value=19;}
__attribute__((visibility("default"))) int private_answer(void){return private_value;}
