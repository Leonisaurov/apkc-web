extern int private_answer(void);
static volatile int public_value;
__attribute__((constructor)) static void init_public(void){public_value=private_answer()+20;}
__attribute__((visibility("default"))) int public_answer(void){return public_value;}
