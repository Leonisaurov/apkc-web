// Executed as AArch64 guest code. Function pointers are guest ABI trampolines,
// never host pointers. Two clears with a scissor test demonstrate real GL state.
__attribute__((visibility("default"))) unsigned long render_probe(
 void (*color)(float,float,float,float), void (*clear)(unsigned),
 void (*enable)(unsigned), void (*scissor)(int,int,int,int),
 void (*disable)(unsigned), unsigned (*swap)(unsigned long,unsigned long),
 unsigned long display,unsigned long surface) {
 color(0,0,1,1); clear(0x4000);
 enable(0x0C11); scissor(0,0,4,3); color(1,0,0,1); clear(0x4000); disable(0x0C11);
 return swap(display,surface);
}
