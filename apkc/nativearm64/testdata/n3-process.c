extern int public_answer(void);
__attribute__((noreturn)) void _start(void){register long x0 __asm__("x0")=public_answer()+3;register long x8 __asm__("x8")=93;__asm__ volatile("svc #0"::"r"(x0),"r"(x8):"memory");__builtin_unreachable();}
