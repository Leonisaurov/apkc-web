package nativearm64

import "testing"

func TestN14VirtualTimersAndClock(t *testing.T) {
	g,e:=NewGuest(26);if e!=nil { t.Fatal(e) }
	p:=uint64(probeHeap+0x100)
	put:=func(a,v uint64){t.Helper();if e:=g.memory.WriteUint(a,8,v);e!=nil{t.Fatal(e)}}
	get:=func(a uint64)uint64{t.Helper();v,e:=g.memory.ReadUint(a,8);if e!=nil{t.Fatal(e)};return v}
	put(p,1);put(p+8,250000000)
	g.cpu.X[8],g.cpu.X[0],g.cpu.X[1]=101,p,0
	if ok,e:=g.threadSyscall(g.cpu,0);!ok||e!=nil||g.threads.mainWait.deadlineNS!=1250000000{t.Fatal(ok,e,g.threads.mainWait)}
	if e:=g.threadSafePoint(g.cpu);e!=nil{t.Fatal(e)}
	if g.threads.mainWait.kind!=""||g.cpu.X[0]!=0||g.threads.virtualNS!=1250000000{t.Fatal(g.threads)}
	g.cpu.X[8],g.cpu.X[0],g.cpu.X[1]=linuxSysClockGetTime,1,p
	if ok,e:=g.threadSyscall(g.cpu,0);!ok||e!=nil||get(p)!=1||get(p+8)!=250000000{t.Fatal(ok,e,get(p),get(p+8))}
	g.cpu.X[8],g.cpu.X[0],g.cpu.X[1]=linuxSysGetTimeOfDay,p,0
	if ok,e:=g.threadSyscall(g.cpu,0);!ok||e!=nil||get(p)!=virtualProcessEpochSeconds+1||get(p+8)!=250000{t.Fatal(ok,e,get(p),get(p+8))}
	put(p,0);put(p+8,1000000000)
	g.cpu.X[8],g.cpu.X[0]=101,p
	if _,e:=g.threadSyscall(g.cpu,0);e!=nil||int64(g.cpu.X[0])!=-22{t.Fatal(e,g.cpu.X[0])}
	g.cpu.X[0]=0
	if _,e:=g.threadSyscall(g.cpu,0);e!=nil||int64(g.cpu.X[0])!=-14{t.Fatal(e,g.cpu.X[0])}
	put(p,0);put(p+8,1000000);put(p+16,7)
	g.cpu.X[8],g.cpu.X[0],g.cpu.X[1],g.cpu.X[2],g.cpu.X[3]=98,p+16,0,7,p
	if _,e:=g.threadSyscall(g.cpu,0);e!=nil{t.Fatal(e)}
	if e:=g.threadSafePoint(g.cpu);e!=nil||int64(g.cpu.X[0])!=-110{t.Fatal(e,g.cpu.X[0])}
	// Absolute monotonic deadline already elapsed: no block.
	put(p,0);put(p+8,1)
	g.cpu.X[8],g.cpu.X[0],g.cpu.X[1],g.cpu.X[2]=115,1,1,p
	if _,e:=g.threadSyscall(g.cpu,0);e!=nil||g.cpu.X[0]!=0||g.threads.mainWait.kind!=""{t.Fatal(e,g.cpu.X[0])}
}
func TestN14SleepAllowsWorkerAndBoundsIdle(t *testing.T) {
	g,e:=NewGuest(26);if e!=nil{t.Fatal(e)}
	entry:=n13ThreadEntry(t,g)
	out,p:=uint64(probeHeap+0x200),uint64(probeHeap+0x100)
	g.cpu.X[0],g.cpu.X[1],g.cpu.X[2],g.cpu.X[3]=out,0,entry,123
	if e=g.threadCreate(g.cpu);e!=nil||g.cpu.X[0]!=0{t.Fatal(e,g.cpu.X[0])}
	g.threads.budget=1000
	if e=g.memory.WriteUint(p,8,1);e!=nil{t.Fatal(e)}
	g.cpu.X[8],g.cpu.X[0],g.cpu.X[1]=101,p,0
	if _,e=g.threadSyscall(g.cpu,0);e!=nil{t.Fatal(e)}
	if e=g.threadSafePoint(g.cpu);e!=nil||g.threads.exited!=1||g.cpu.X[0]!=0{t.Fatal(e,g.threads.exited)}
	if e=g.memory.WriteUint(p,8,31);e!=nil{t.Fatal(e)}
	g.cpu.X[8],g.cpu.X[0]=101,p
	if _,e=g.threadSyscall(g.cpu,0);e!=nil{t.Fatal(e)}
	if e=g.threadSafePoint(g.cpu);e==nil||g.threads.mainWait.kind!="sleep"{t.Fatal("idle budget not enforced",e)}
}
