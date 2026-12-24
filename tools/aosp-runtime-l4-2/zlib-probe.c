/* Diagnostic consumer only; all compression routines are provided by libz.so. */
#include <zlib.h>
#ifdef STANDALONE
#include <stdio.h>
#endif
static unsigned char input[4096], encoded[8192], decoded[4096];
static int same(unsigned n) { for(unsigned i=0;i<n;i++) if(input[i]!=decoded[i]) return 0; return 1; }
unsigned long l2_checksum(void) {
  static const unsigned char msg[]="123456789";
  return crc32(0,msg,9);
}
/* Separate diagnostic for the first failing roundtrip; no success substitution. */
static unsigned long trace[6];
unsigned long l2_trace(unsigned i) { return i<6?trace[i]:~0UL; }
int l2_level0(void) {
  for(unsigned i=0;i<sizeof(input);i++) input[i]=(i*17u+i/11u)%251u;
  uLongf n=sizeof(encoded), m=sizeof(decoded);
  int r=compress2(encoded,&n,input,sizeof(input),0);
  trace[0]=(unsigned long)(long)r; trace[1]=n;
  trace[2]=crc32(0,encoded,n<=sizeof(encoded)?n:0);
  if(r!=Z_OK||n>sizeof(encoded)) return 1;
  r=uncompress(decoded,&m,encoded,n);
  trace[3]=(unsigned long)(long)r; trace[4]=m;
  trace[5]=crc32(0,decoded,m<=sizeof(decoded)?m:0);
  return r==Z_OK&&m==sizeof(input)&&same(m)?0:2;
}
int l2_probe(void) {
  for(unsigned i=0;i<sizeof(input);i++) input[i]=(i*17u+i/11u)%251u;
  for(int level=0;level<=9;level++) {
    uLongf n=sizeof(encoded),m=sizeof(decoded);
    if(compress2(encoded,&n,input,sizeof(input),level)!=Z_OK) return 10+level;
    if(uncompress(decoded,&m,encoded,n)!=Z_OK||m!=sizeof(input)||!same(m)) return 20+level;
  }
  for(unsigned i=0;i<32;i++) {
    unsigned n=(i*137u)%sizeof(input);
    uLongf cap=sizeof(encoded),out=sizeof(decoded);
    if(compress2(encoded,&cap,input,n,i%10)!=Z_OK) return 40;
    if(uncompress(decoded,&out,encoded,cap)!=Z_OK||out!=n||!same(n)) return 41;
  }
  z_stream d={0},z={0};
  static const unsigned char dict[]="apkc-runtime-dictionary";
  if(deflateInit(&d,6)!=Z_OK) return 50;
  if(deflateSetDictionary(&d,dict,sizeof(dict))!=Z_OK) return 51;
  d.next_in=input; d.avail_in=sizeof(input);
  d.next_out=encoded; d.avail_out=sizeof(encoded);
  if(deflate(&d,Z_FINISH)!=Z_STREAM_END) return 52;
  unsigned n=d.total_out;
  if(deflateEnd(&d)!=Z_OK) return 53;
  if(inflateInit(&z)!=Z_OK) return 54;
  z.next_in=encoded; z.avail_in=n; z.next_out=decoded; z.avail_out=sizeof(decoded);
  if(inflate(&z,Z_NO_FLUSH)!=Z_NEED_DICT) return 55;
  if(inflateSetDictionary(&z,dict,sizeof(dict))!=Z_OK) return 56;
  if(inflate(&z,Z_FINISH)!=Z_STREAM_END||z.total_out!=sizeof(input)||!same(sizeof(input))) return 57;
  if(inflateEnd(&z)!=Z_OK) return 58;
  z_stream g={0},h={0};
  if(deflateInit2(&g,6,Z_DEFLATED,31,8,Z_DEFAULT_STRATEGY)!=Z_OK) return 60;
  g.next_in=input;g.avail_in=sizeof(input);g.next_out=encoded;g.avail_out=sizeof(encoded);
  if(deflate(&g,Z_FINISH)!=Z_STREAM_END) return 61;
  n=g.total_out;
  if(deflateEnd(&g)!=Z_OK) return 62;
  if(inflateInit2(&h,31)!=Z_OK) return 63;
  h.next_in=encoded;h.avail_in=n;h.next_out=decoded;h.avail_out=sizeof(decoded);
  if(inflate(&h,Z_FINISH)!=Z_STREAM_END||h.total_out!=sizeof(input)||!same(sizeof(input))) return 64;
  if(inflateEnd(&h)!=Z_OK) return 65;
  uLongf out=sizeof(decoded); unsigned char bad[]={0,1,2,3};
  if(uncompress(decoded,&out,bad,sizeof(bad))!=Z_DATA_ERROR) return 70;
  return 0;
}
#ifdef STANDALONE
int main(void) { unsigned long c=l2_checksum(); int r=l2_probe(); printf("crc=%08lx corpus=%d\n",c,r); return c!=0xcbf43926UL||r!=0; }
#endif

static void prepare(void){for(unsigned i=0;i<sizeof(input);i++) input[i]=(i*17u+i/11u)%251u;}
int l42_roundtrip(unsigned level,unsigned len){if(level>9||len>sizeof(input))return 90;prepare();uLongf n=sizeof(encoded),m=sizeof(decoded);if(compress2(encoded,&n,input,len,level)!=Z_OK)return 1;if(uncompress(decoded,&m,encoded,n)!=Z_OK)return 2;return m==len&&same(len)?0:3;}
int l42_dictionary(void){prepare();
  z_stream d={0},z={0};
  static const unsigned char dict[]="apkc-runtime-dictionary";
  if(deflateInit(&d,6)!=Z_OK) return 50;
  if(deflateSetDictionary(&d,dict,sizeof(dict))!=Z_OK) return 51;
  d.next_in=input; d.avail_in=sizeof(input);
  d.next_out=encoded; d.avail_out=sizeof(encoded);
  if(deflate(&d,Z_FINISH)!=Z_STREAM_END) return 52;
  unsigned n=d.total_out;
  if(deflateEnd(&d)!=Z_OK) return 53;
  if(inflateInit(&z)!=Z_OK) return 54;
  z.next_in=encoded; z.avail_in=n; z.next_out=decoded; z.avail_out=sizeof(decoded);
  if(inflate(&z,Z_NO_FLUSH)!=Z_NEED_DICT) return 55;
  if(inflateSetDictionary(&z,dict,sizeof(dict))!=Z_OK) return 56;
  if(inflate(&z,Z_FINISH)!=Z_STREAM_END||z.total_out!=sizeof(input)||!same(sizeof(input))) return 57;
  if(inflateEnd(&z)!=Z_OK) return 58;

return 0;}
int l42_gzip(void){prepare();unsigned n;
  z_stream g={0},h={0};
  if(deflateInit2(&g,6,Z_DEFLATED,31,8,Z_DEFAULT_STRATEGY)!=Z_OK) return 60;
  g.next_in=input;g.avail_in=sizeof(input);g.next_out=encoded;g.avail_out=sizeof(encoded);
  if(deflate(&g,Z_FINISH)!=Z_STREAM_END) return 61;
  n=g.total_out;
  if(deflateEnd(&g)!=Z_OK) return 62;
  if(inflateInit2(&h,31)!=Z_OK) return 63;
  h.next_in=encoded;h.avail_in=n;h.next_out=decoded;h.avail_out=sizeof(decoded);
  if(inflate(&h,Z_FINISH)!=Z_STREAM_END||h.total_out!=sizeof(input)||!same(sizeof(input))) return 64;
  if(inflateEnd(&h)!=Z_OK) return 65;

return 0;}
int l42_bad(void){
  uLongf out=sizeof(decoded); unsigned char bad[]={0,1,2,3};
  if(uncompress(decoded,&out,bad,sizeof(bad))!=Z_DATA_ERROR) return 70;
  return 0;
}
