import java.util.concurrent.atomic.AtomicReference;
public class AtomicBad { public void f(AtomicReference<String> a) { a.set(Integer.valueOf(1)); } }
