import java.util.concurrent.atomic.AtomicReference;
public class AtomicReferenceBad { public Integer f(AtomicReference<String> v) { return v.get(); } }
