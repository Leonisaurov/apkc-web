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

// All function pointers in this table are guest trampolines. The vertex
// buffer and both shader strings are read from emulated memory.
struct program_api {
 unsigned (*createShader)(unsigned);
 void (*shaderSource)(unsigned,int,const char *const*,const int*);
 void (*compileShader)(unsigned);
 void (*getShaderiv)(unsigned,unsigned,int*);
 unsigned (*createProgram)(void);
 void (*attachShader)(unsigned,unsigned);
 void (*linkProgram)(unsigned);
 void (*getProgramiv)(unsigned,unsigned,int*);
 void (*useProgram)(unsigned);
 void (*genBuffers)(int,unsigned*);
 void (*bindBuffer)(unsigned,unsigned);
 void (*bufferData)(unsigned,unsigned long,const void*,unsigned);
 void (*attrib)(unsigned,int,unsigned,unsigned char,int,const void*);
 void (*enableAttrib)(unsigned);
 void (*drawArrays)(unsigned,int,int);
 void (*clearColor)(float,float,float,float);
 void (*clear)(unsigned);
 void (*deleteBuffers)(int,const unsigned*);
 void (*deleteShader)(unsigned);
 void (*deleteProgram)(unsigned);
 unsigned (*swap)(unsigned long,unsigned long);
};
__attribute__((visibility("default"))) unsigned long render_program_probe(const struct program_api *a, unsigned long display,unsigned long surface) {
 const char* vs[]={"#version 300 es\n","layout(location=0) in vec2 p; void main(){gl_Position=vec4(p,0.0,1.0);}\n"};
 const char* fs="#version 300 es\nprecision mediump float; out vec4 outColor; void main(){outColor=vec4(0.0,1.0,0.0,1.0);}\n";
 const int vlen[]={-1, -1};
 static const float vertices[]={-1,-1,0,-1,-1,1,0,1};
 int ok=0;unsigned v=a->createShader(0x8B31),f=a->createShader(0x8B30);
 a->shaderSource(v,2,vs,vlen);a->compileShader(v);a->getShaderiv(v,0x8B81,&ok);if(!ok)return 2;
 a->shaderSource(f,1,&fs,0);a->compileShader(f);a->getShaderiv(f,0x8B81,&ok);if(!ok)return 3;
 unsigned p=a->createProgram();a->attachShader(p,v);a->attachShader(p,f);a->linkProgram(p);a->getProgramiv(p,0x8B82,&ok);if(!ok)return 4;
 a->useProgram(p);unsigned buf=0;a->genBuffers(1,&buf);a->bindBuffer(0x8892,buf);a->bufferData(0x8892,sizeof(vertices),vertices,0x88E4);
 a->attrib(0,2,0x1406,0,0,0);a->enableAttrib(0);
 a->clearColor(0,0,1,1);a->clear(0x4000);a->drawArrays(5,0,4);
 unsigned result=a->swap(display,surface);
 a->useProgram(0);a->deleteBuffers(1,&buf);a->deleteProgram(p);a->deleteShader(v);a->deleteShader(f);return result;
}
