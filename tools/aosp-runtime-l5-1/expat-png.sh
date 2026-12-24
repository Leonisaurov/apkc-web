#!/usr/bin/env bash
set -euxo pipefail
D="$E/expat-png"; mkdir -p "$D"
O="$T/root/system/lib64"; R="$T/free-root"; F="$R/system/lib64"
CC="$N/aarch64-linux-android26-clang"
for pair in 'expat 412814afacb0c3589abce5bace9898650409acab' 'libpng ce54804b8a95472b0aa57bd0ce48db5056128eff'; do
 read -r n sha <<< "$pair"; mkdir -p "$D/$n"
 git clone --depth 1 --branch android-8.0.0_r1 "https://android.googlesource.com/platform/external/$n" "$T/$n"
 test "$(git -C "$T/$n" rev-parse HEAD)" = "$sha"
 git -C "$T/$n" rev-parse HEAD > "$D/$n/commit.txt"
 git -C "$T/$n" ls-files --stage > "$D/$n/git-index.txt"
 (cd "$T/$n"; find . -type f \( -name Android.bp -o -name Android.mk -o -name NOTICE -o -name LICENSE -o -name COPYING -o -name 'MODULE_LICENSE*' \) -not -path './.git/*' -exec cp --parents '{}' "$D/$n/" \;)
done
flags=(-O3 -fPIC -fstack-protector-strong -D_FORTIFY_SOURCE=2 -fno-vectorize -fno-slp-vectorize -march=armv8-a -mno-outline-atomics "-ffile-prefix-map=$T=/apkc/aosp")
link=(-shared -Wl,--no-undefined,-z,relro,-z,now,-z,noexecstack -nodefaultlibs -L"$F" -Wl,-rpath-link,"$F" -lc -lm)
X=$(dirname "$(find "$T/expat" -name xmlparse.c -print -quit)")
cfg=$(dirname "$(find "$T/expat" -name expat_config.h -print -quit)")
test -f "$cfg/expat_config.h"
for out in first second; do
 mkdir -p "$T/$out"
 (cd "$X"; /usr/bin/time -v -o "$D/expat/$out.time" "$CC" "${flags[@]}" -DXML_DTD -DXML_NS -DXML_CONTEXT_BYTES=1024 -DBYTEORDER=1234 -DXML_POOR_ENTROPY -DHAVE_MEMMOVE -DHAVE_EXPAT_CONFIG_H -I"$cfg" xmlparse.c xmltok.c xmlrole.c "${link[@]}" -Wl,-soname,libexpat.so -o "$T/$out/libexpat.so")
 (cd "$T/libpng"; /usr/bin/time -v -o "$D/libpng/$out.time" "$CC" "${flags[@]}" -DPNG_ARM_NEON_OPT=0 -I"$T/zlib/src" png.c pngerror.c pngget.c pngmem.c pngpread.c pngread.c pngrio.c pngrtran.c pngrutil.c pngset.c pngtrans.c pngwio.c pngwrite.c pngwtran.c pngwutil.c "${link[@]}" -l:libz.so -Wl,-soname,libpng.so -o "$T/$out/libpng.so")
done
for n in libexpat libpng; do
 cmp "$T/first/$n.so" "$T/second/$n.so"
 cp "$T/first/$n.so" "$F/"
 cp "$T/first/$n.so" "$D/"
 cp "$T/api26/extracted/lib64/$n.so" "$O/"
 readelf -h -dW -rW --dyn-syms --version-info "$F/$n.so" > "$D/$n.candidate.elf.txt"
 readelf -h -dW -rW --dyn-syms --version-info "$O/$n.so" > "$D/$n.original.elf.txt"
done
# SDK Expat/PNG may need historical libstdc++; keep it only in oracle root.
cp "$T/api26/extracted/lib64/libstdc++.so" "$O/"
cat > "$D/probe.c" <<'EOF'
#include <expat.h>
#include <png.h>
#include <stdio.h>
#include <string.h>
#include <dlfcn.h>
static int starts,ends,chars;
static void start(void*u,const XML_Char*n,const XML_Char**a){(void)u;(void)n;(void)a;starts++;}
static void end(void*u,const XML_Char*n){(void)u;(void)n;ends++;}
static void data(void*u,const XML_Char*s,int n){(void)u;(void)s;chars+=n;}
static int provider(void*p,const char*want){Dl_info d;if(!dladdr(p,&d)||!d.dli_fname)return 0;fprintf(stderr,"provider=%s\n",d.dli_fname);return strstr(d.dli_fname,want)!=NULL;}
int main(int argc,char**argv){
 if(argc!=3)return 1;
 const char*x="<root><child x='7'>a&amp;b</child></root>";
 XML_Parser p=XML_ParserCreate(NULL);if(!p)return 2;
 XML_SetElementHandler(p,start,end);XML_SetCharacterDataHandler(p,data);
 for(unsigned i=0;i<strlen(x);i++)if(XML_Parse(p,x+i,1,i+1==strlen(x))!=XML_STATUS_OK)return 3;
 XML_ParserFree(p);if(starts!=2||ends!=2||chars!=3)return 4;
 p=XML_ParserCreate(NULL);if(!p)return 5;
 int err=XML_Parse(p,"<a></b>",7,1);XML_ParserFree(p);if(err!=XML_STATUS_ERROR)return 6;
 FILE*f=fopen(argv[1],"rb");if(!f)return 7;
 png_structp png=png_create_read_struct(PNG_LIBPNG_VER_STRING,NULL,NULL,NULL);if(!png)return 8;
 png_infop info=png_create_info_struct(png);if(!info)return 9;
 if(setjmp(png_jmpbuf(png)))return 10;
 png_init_io(png,f);png_read_info(png,info);
 if(png_get_image_width(png,info)!=2||png_get_image_height(png,info)!=2||png_get_rowbytes(png,info)!=8)return 11;
 unsigned char a[16];png_bytep rows[2]={a,a+8};png_read_image(png,rows);png_read_end(png,info);
 const unsigned char want[]={255,0,0,255,0,255,0,128,0,0,255,255,255,255,255,0};
 if(memcmp(a,want,16))return 12;
 png_destroy_read_struct(&png,&info,NULL);fclose(f);
 if(!provider((void*)XML_Parse,argv[2])||!provider((void*)png_read_image,argv[2]))return 13;
 puts("fragmented XML, malformed XML, exact RGBA pixels PASS");return 0;
}
EOF
python3 - "$D/fixture.png" <<'PY'
import struct,zlib,sys
def chunk(k,b):return struct.pack(">I",len(b))+k+b+struct.pack(">I",zlib.crc32(k+b)&0xffffffff)
raw=bytes([0,255,0,0,255,0,255,0,128,0,0,0,255,255,255,255,255,0])
open(sys.argv[1],"wb").write(b"\x89PNG\r\n\x1a\n"+chunk(b"IHDR",struct.pack(">IIBBBBB",2,2,8,6,0,0,0))+chunk(b"IDAT",zlib.compress(raw))+chunk(b"IEND",b""))
PY
"$CC" -O0 -D_GNU_SOURCE -I"$X" -I"$T/libpng" "$D/probe.c" -L"$O" -Wl,-rpath-link,"$O" -l:libexpat.so -l:libpng.so -lz -ldl -o "$D/probe"
set +e
timeout 60 qemu-aarch64 -L "$T/root" -E LD_LIBRARY_PATH="$O" "$D/probe" "$D/fixture.png" root/system/lib64 > "$D/original.stdout" 2> "$D/original.stderr"; a=$?
timeout 60 qemu-aarch64 -strace -L "$R" -E LD_LIBRARY_PATH="$F" "$D/probe" "$D/fixture.png" free-root > "$D/candidate.stdout" 2> "$D/candidate.strace"; b=$?
diff -u "$D/original.stdout" "$D/candidate.stdout" > "$D/diff"; c=$?
set -e
printf 'original=%s\ncandidate=%s\ndiff=%s\n' "$a" "$b" "$c" > "$D/status"
test "$a" = 0
test "$b" = 0
test "$c" = 0
! grep -F "$O/" "$D/candidate.strace"
