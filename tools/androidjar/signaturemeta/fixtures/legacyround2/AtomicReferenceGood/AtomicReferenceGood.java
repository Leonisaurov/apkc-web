import java.util.concurrent.atomic.AtomicReference;
public class AtomicReferenceGood { public String f(AtomicReference<String> v) { return v.get(); } }
