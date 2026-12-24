package nativearm64
import "testing"
func TestL631FutexBitset(t *testing.T) {
    g,e:=NewGuest(26);if e!=nil{t.Fatal(e)}
    const addr=0x6a000000
    if e=g.memory.Map(addr,make([]byte,4096));e!=nil{t.Fatal(e)}
    a,b,c:=&CPU{},&CPU{},&CPU{}
    g.threads.workers=[]*guestThread{
        {id:101,cpu:a,state:guestThreadBlocked,wait:guestThreadWait{kind:"futex",address:addr,futexMask:1}},
        {id:102,cpu:b,state:guestThreadBlocked,wait:guestThreadWait{kind:"futex",address:addr,futexMask:2}},
        {id:103,cpu:c,state:guestThreadBlocked,wait:guestThreadWait{kind:"futex",address:addr+4,futexMask:1}},
    }
    if got:=g.wakeThreadsBitset(addr,0,1);got!=0{t.Fatal("zero limit",got)}
    if got:=g.wakeThreadsBitset(addr,10,4);got!=0{t.Fatal("nonmatching wake",got)}
    if got:=g.wakeThreadsBitset(addr,1,1);got!=1{t.Fatal("matching wake",got)}
    if g.threads.workers[0].state!=guestThreadReady||g.threads.workers[1].state!=guestThreadBlocked||g.threads.workers[2].state!=guestThreadBlocked{t.Fatal("wrong waiter")}
    if got:=g.wakeThreads(addr,1);got!=1{t.Fatal("ordinary wake must also match bitset waiter",got)}
    if g.threads.workers[2].state!=guestThreadBlocked{t.Fatal("wrong address")}
    g.threads.workers=nil
    x:=g.cpu
    invoke:=func(op,val,deadline,mask uint64)uint64{
        x.X[8]=98;x.X[0]=addr;x.X[1]=op;x.X[2]=val;x.X[3]=deadline;x.X[5]=mask
        ok,err:=g.threadSyscall(x,0);if !ok||err!=nil{t.Fatalf("syscall %d: %v",op,err)};return x.X[0]
    }
    if v:=invoke(10,1,0,0);v!=^uint64(21){t.Fatal("zero mask",v)}
    if v:=invoke(9,1,0,1);v!=^uint64(10){t.Fatal("mismatched value",v)}
    g.threads.virtualNS=1000
    if e=g.memory.WriteUint(addr+16,8,0);e!=nil{t.Fatal(e)}
    if e=g.memory.WriteUint(addr+24,8,3000);e!=nil{t.Fatal(e)}
    if v:=invoke(9,0,addr+16,2);v!=0||g.threads.mainWait.deadlineNS!=3000{t.Fatal("absolute deadline",v,g.threads.mainWait)}
    g.threads.virtualNS=2999;if e=g.refreshThreads();e!=nil{t.Fatal(e)};if g.threads.mainWait.kind==""{t.Fatal("early timeout")}
    g.threads.virtualNS=3000;if e=g.refreshThreads();e!=nil{t.Fatal(e)};if g.threads.mainWait.kind!=""||x.X[0]!=^uint64(109){t.Fatal("timeout",x.X[0])}
}
