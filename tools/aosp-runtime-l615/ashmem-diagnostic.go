//go:build js && wasm

package nativearm64

import "fmt"

// Test-only API26 ashmem kernel boundary. Real libcutils ashmem_create_region
// performs open/fstat/ioctl and the original gralloc DSO performs mmap.
// This is not an emulation of Binder FD transfer or Linux reclaim.
type l621Region struct {
    name string
    data []byte
    mapped bool
}
type l621Mapping struct { region *l621Region; length uint64 }
type l621Ashmem struct {
    g *Guest
    regions map[int]*l621Region
    maps map[uint64]l621Mapping
    next uint64
    allocated, opened, closed, mapped, unmapped, duplicated int
}
func newL621Ashmem(g *Guest) *l621Ashmem {
    return &l621Ashmem{g:g,regions:map[int]*l621Region{},maps:map[uint64]l621Mapping{},next:0x60000000}
}
func (a *l621Ashmem) open(c *CPU) error {
    if c.X[1]&3!=2||len(a.regions)>=8{return a.g.failGuestSyscall(c,22)}
    fd,e:=a.g.OpenVirtualFileDescriptor("ashmem-l621");if e!=nil{return a.g.failGuestSyscall(c,24)}
    a.regions[fd]=&l621Region{};a.opened++;c.X[0]=uint64(fd);return nil
}
func (a *l621Ashmem) close(c *CPU) bool {
    fd:=int(int32(c.X[0]));if a.regions[fd]==nil{return false}
    delete(a.regions,fd);delete(a.g.fileDescriptors,fd);a.closed++;c.X[0]=0;return true
}
func (a *l621Ashmem) hook(){
    for _,name:=range []string{"fstat","ioctl","mmap","mmap64","munmap","dup"} {
        name:=name;addr:=a.g.stub(name);fallback:=a.g.cpu.Imports[addr]
        a.g.cpu.Imports[addr]=func(c *CPU)error{
            fd:=int(int32(c.X[0]));if name=="mmap"||name=="mmap64"{fd=int(int32(c.X[4]))}
            if name=="munmap"{
                m,ok:=a.maps[c.X[0]];if !ok{return fallback(c)}
                if c.X[1]!=m.length{return a.g.failGuestSyscall(c,22)}
                if err:=c.Memory.Unmap(c.X[0],m.length);err!=nil{return err}
                delete(a.maps,c.X[0]);a.unmapped++;c.X[0]=0;return nil
            }
            r:=a.regions[fd];if r==nil{return fallback(c)}
            switch name{
            case "dup":
                if len(a.regions)>=8{return a.g.failGuestSyscall(c,24)}
                copyFD,e:=a.g.OpenVirtualFileDescriptor("ashmem-l621-duplicate");if e!=nil{return a.g.failGuestSyscall(c,24)}
                a.regions[copyFD]=r;a.duplicated++;c.X[0]=uint64(copyFD)
            case "fstat":
                // API26 AArch64 struct stat: st_mode at 16, st_rdev at 32.
                if err:=c.Memory.Write(c.X[1],make([]byte,128));err!=nil{return err}
                if err:=c.Memory.WriteUint(c.X[1]+16,4,0x2180);err!=nil{return err}
                if err:=c.Memory.WriteUint(c.X[1]+32,8,0x0a3a);err!=nil{return err}
                c.X[0]=0
            case "ioctl":
                switch c.X[1] {
                case 0x41007701:
                    n,e:=readCStringLimit(c.Memory,c.X[2],256);if e!=nil{return a.g.failGuestSyscall(c,14)};r.name=n;c.X[0]=0
                case 0x40087703:
                    n:=c.X[2];if r.mapped||len(r.data)!=0||n==0||n>65536||n%4096!=0||a.allocated+int(n)>524288{return a.g.failGuestSyscall(c,22)}
                    r.data=make([]byte,int(n));a.allocated+=int(n);c.X[0]=0
                case 0x7704:
                    c.X[0]=uint64(len(r.data))
                default:return a.g.failGuestSyscall(c,25)
                }
            case "mmap","mmap64":
                n:=c.X[1];if c.X[0]!=0||n==0||n!=uint64(len(r.data))||c.X[2]!=3||c.X[3]!=1||c.X[5]!=0||len(a.maps)>=16{
                    if err:=a.g.failGuestSyscall(c,22);err!=nil{return err};c.X[0]=^uint64(0);return nil
                }
                base:=a.next;a.next+=n+4096
                if err:=c.Memory.Map(base,r.data);err!=nil{return fmt.Errorf("ashmem map: %w",err)}
                if err:=c.Memory.Protect(base,n,guestRead|guestWrite);err!=nil{_ = c.Memory.Unmap(base,n);return fmt.Errorf("ashmem protect: %w",err)}
                r.mapped=true;a.maps[base]=l621Mapping{r,n};a.mapped++;c.X[0]=base
            }
            return nil
        }
    }
}
