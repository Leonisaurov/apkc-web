/* Diagnostic only: same AArch64 consumer on QEMU, Go and WASM. */
#include <zlib.h>
#include <stdint.h>
#include <stddef.h>
#include <string.h>
static unsigned char input[4096],encoded[8192],decoded[4096];
static uint64_t trace[32];
static uint64_t digest(const unsigned char*p,unsigned n){
 uint64_t h=14695981039346656037ULL;
 for(unsigned i=0;i<n;i++)h=(h^p[i])*1099511628211ULL;
 return h;
}
static uint64_t rc(int v){return (uint64_t)(int64_t)v;}
uint64_t l69_trace(unsigned i){return i<32?trace[i]:~0ULL;}
unsigned l69_run(unsigned mode,unsigned level,unsigned len){
 if(len>4096||level>9||mode>2)return 1;
 for(unsigned i=0;i<32;i++)trace[i]=~0ULL;
 for(unsigned i=0;i<sizeof(input);i++)input[i]=(i*17u+i/11u)%251u;
 memset(decoded,0xa5,sizeof(decoded));
 uLongf n=sizeof(encoded),m=sizeof(decoded);int v;
 static const unsigned char dict[]="apkc-runtime-dictionary";
 if(mode==1){
  static const unsigned char fixed[]={0x78,0x01,0x01,0x09,0x00,0xf6,0xff,0x31,0x32,0x33,0x34,0x35,0x36,0x37,0x38,0x39,0x09,0x1e,0x01,0xde};
  memcpy(encoded,fixed,sizeof(fixed));memcpy(input,"123456789",9);n=sizeof(fixed);len=9;v=Z_OK;
 }else if(mode==2){
  z_stream d={0};v=deflateInit(&d,6);trace[26]=rc(v);if(v!=Z_OK)return 0;
  v=deflateSetDictionary(&d,dict,sizeof(dict));trace[27]=rc(v);if(v!=Z_OK){deflateEnd(&d);return 0;}
  d.next_in=input;d.avail_in=len;d.next_out=encoded;d.avail_out=sizeof(encoded);
  v=deflate(&d,Z_FINISH);trace[28]=rc(v);n=d.total_out;trace[29]=rc(deflateEnd(&d));
  v=v==Z_STREAM_END?Z_OK:v;
 }else v=compress2(encoded,&n,input,len,level);
 trace[0]=rc(v);trace[1]=n;trace[16]=digest(input,len);trace[17]=adler32(1,input,len);trace[25]=zlibCompileFlags();
 if(v!=Z_OK||n>sizeof(encoded))return 0;
 trace[2]=digest(encoded,n);
 if(n>=4)trace[3]=((uint64_t)encoded[n-4]<<24)|((uint64_t)encoded[n-3]<<16)|((uint64_t)encoded[n-2]<<8)|encoded[n-1];
 v=uncompress(decoded,&m,encoded,n);trace[4]=rc(v);trace[5]=m;trace[6]=digest(decoded,m<=sizeof(decoded)?m:0);
 trace[7]=len;for(unsigned i=0;i<len;i++)if(decoded[i]!=input[i]){trace[7]=i;break;}
 memset(decoded,0xa5,sizeof(decoded));
 z_stream z={0};v=inflateInit(&z);trace[8]=rc(v);if(v!=Z_OK)return 0;
 z.next_in=encoded;z.avail_in=n;z.next_out=decoded;z.avail_out=sizeof(decoded);
 v=inflate(&z,Z_NO_FLUSH);trace[9]=rc(v);trace[10]=z.total_in;trace[11]=z.total_out;trace[12]=z.adler;trace[13]=z.avail_in;trace[14]=z.avail_out;
 if(mode==2){trace[20]=adler32(1,dict,sizeof(dict));trace[21]=z.adler;v=inflateSetDictionary(&z,dict,sizeof(dict));trace[19]=rc(v);if(v==Z_OK)trace[22]=rc(inflate(&z,Z_FINISH));trace[23]=z.total_out;trace[24]=digest(decoded,z.total_out<=sizeof(decoded)?z.total_out:0);}
 trace[30]=digest(decoded,z.total_out<=sizeof(decoded)?z.total_out:0);trace[31]=z.adler;
 trace[15]=rc(inflateEnd(&z));return 0;
}
