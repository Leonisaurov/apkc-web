import java.util.concurrent.atomic.AtomicReferenceArray;
public class AtomicArrayBad { public Integer f(AtomicReferenceArray<String> v) { return v.get(0); } }
