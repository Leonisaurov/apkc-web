/* SPDX-License-Identifier: Apache-2.0
 * Execute source-built libdl wrappers, resolve real source-built libz code.
 * No direct DT_NEEDED on libz: the guest must load it via dlopen.
 */
#include <dlfcn.h>
#include <stdint.h>
#include <stddef.h>
typedef unsigned long (*crc_fn)(unsigned long,const unsigned char*,unsigned);
static void *handle;
static crc_fn crc;
uintptr_t l610_open_crc(void) {
    if(handle) return 0;
    handle=dlopen("libz.so",RTLD_NOW|RTLD_LOCAL);
    if(!handle)return 0;
    crc=(crc_fn)dlsym(handle,"crc32");
    return (uintptr_t)crc;
}
uint64_t l610_crc(void) {
    static const unsigned char data[]="123456789";
    return crc ? crc(0,data,9) : UINT64_MAX;
}
unsigned l610_errors(void) {
    if(!handle)return 1;
    (void)dlerror();
    if(dlsym(handle,"__apkc_l610_nonexistent_crc_symbol")!=0)return 2;
    if(dlerror()==0)return 3;
    if(dlerror()!=0)return 4;
    return 0;
}
unsigned l610_noload(void) {
    if(!handle)return 1;
    void *again=dlopen("libz.so",RTLD_NOW|RTLD_NOLOAD);
    if(again!=handle)return 2;
    return dlclose(again)==0 ? 0 : 3;
}
unsigned l610_close(void) {
    if(!handle)return 1;
    int rc=dlclose(handle);
    handle=0;crc=0;
    return rc==0 ? 0 : 2;
}
