import java.util.concurrent.atomic.AtomicReferenceArray;
public class AtomicArrayGood { public String f(AtomicReferenceArray<String> v) { return v.get(0); } }
