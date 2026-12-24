extern int private_answer(void);
__attribute__((visibility("default"))) int bad(void){return private_answer();}
