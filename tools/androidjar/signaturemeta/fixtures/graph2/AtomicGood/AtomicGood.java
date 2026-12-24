import java.util.concurrent.atomic.AtomicReference;
public class AtomicGood { public String f(AtomicReference<String> a) { a.set("ok"); return a.get(); } }
