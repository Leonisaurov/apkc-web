#!/usr/bin/env bash
# Diagnostic only: same consumer and DSOs on original and all-source roots.
set -euxo pipefail
D="$E/cross-dso"; mkdir -p "$D"
O="$T/root/system/lib64"; R="$T/free-root"; F="$R/system/lib64"
CC="$N/aarch64-linux-android26-clang++"
cat > "$D/contract.h" <<'EOF'
#pragma once
#include <stdexcept>
struct Base { virtual ~Base(); virtual int value() const = 0; };
struct Derived : Base { ~Derived() override; int value() const override; };
struct Error : std::runtime_error { explicit Error(const char* s); ~Error() override; };
extern "C" Base* create();
extern "C" void throw_error(int*);
extern "C" int relay(int*);
extern "C" int throw_back(int*);
EOF
cat > "$D/producer.cpp" <<'EOF'
#include "contract.h"
Base::~Base() {}
Derived::~Derived() {}
int Derived::value() const { return 26; }
Error::Error(const char* s):std::runtime_error(s){}
Error::~Error(){}
extern "C" Base* create(){return new Derived;}
extern "C" void throw_error(int* n){
 struct Guard{int* p; ~Guard(){++*p;}} g{n};
 throw Error("oreo");
}
EOF
cat > "$D/relay.cpp" <<'EOF'
#include "contract.h"
#include <cstring>
extern "C" int relay(int* n){
 try { throw_error(n); } catch(const Error& e){return std::strcmp(e.what(),"oreo")==0?26:-1;}
 return -2;
}
extern "C" int throw_back(int* n){
 try { throw_error(n); } catch(const Error&) { ++*n; throw; }
 return -1;
}
EOF
cat > "$D/main.cpp" <<'EOF'
#include "contract.h"
#include <cstdio>
#include <cstring>
#include <typeinfo>
#include <dlfcn.h>
int main(int argc,char**argv){
 Base* b=create();
 if(!b||b->value()!=26||!dynamic_cast<Derived*>(b)||typeid(*b)!=typeid(Derived))return 1;
 delete b;
 int n=0;if(relay(&n)!=26||n!=1)return 2;
 try{throw_back(&n);return 3;}catch(const Error& e){if(std::strcmp(e.what(),"oreo")||n!=3)return 4;}
 Dl_info di{};
 if(!dladdr((void*)&typeid(std::runtime_error),&di)||!di.dli_fname)return 5;
 fprintf(stderr,"runtime RTTI provider=%s\n",di.dli_fname);
 if(argc==2&&!strstr(di.dli_fname,argv[1]))return 6;
 puts("cross-DSO throw/catch/rethrow, cleanup, RTTI, dynamic_cast PASS");return 0;
}
EOF
flags=(-O0 -std=c++14 -fexceptions -frtti -nostdinc++ -I"$T/libcxx/include" -I"$B/libc/include" -U__ANDROID_API__ -D__ANDROID_API__=10000)
libs=(-nostdlib++ -L"$O" -Wl,-rpath-link,"$O" -l:libc++.so -lc -lm -ldl)
"$CC" "${flags[@]}" -fPIC -shared "$D/producer.cpp" -Wl,-soname,libl51producer.so,--no-undefined "${libs[@]}" -o "$D/libl51producer.so"
"$CC" "${flags[@]}" -fPIC -shared "$D/relay.cpp" -L"$D" -ll51producer -Wl,-soname,libl51relay.so,--no-undefined "${libs[@]}" -o "$D/libl51relay.so"
"$CC" "${flags[@]}" "$D/main.cpp" -L"$D" -ll51relay -ll51producer -Wl,-rpath-link,"$D" "${libs[@]}" -o "$D/probe"
for f in "$D/"*.so "$D/probe"; do readelf -h -dW -rW --dyn-syms "$f" > "$f.elf.txt"; done
# Test binaries only, no copies of SDK binaries in the artifact.
mkdir -p "$T/l51-test-dsos"; cp "$D/"*.so "$T/l51-test-dsos/"
P="$T/l51-test-dsos"
set +e
timeout 60 qemu-aarch64 -L "$T/root" -E LD_LIBRARY_PATH="$P:$O" "$D/probe" > "$D/original.stdout" 2> "$D/original.stderr"; a=$?
timeout 60 qemu-aarch64 -strace -L "$R" -E LD_LIBRARY_PATH="$P:$F" "$D/probe" free-root > "$D/candidate.stdout" 2> "$D/candidate.strace"; b=$?
diff -u "$D/original.stdout" "$D/candidate.stdout" > "$D/diff"; c=$?
set -e
printf 'original=%s\ncandidate=%s\ndiff=%s\n' "$a" "$b" "$c" > "$D/status"
test "$a" = 0 && test "$b" = 0 && test "$c" = 0
! grep -F "$O/" "$D/candidate.strace"
