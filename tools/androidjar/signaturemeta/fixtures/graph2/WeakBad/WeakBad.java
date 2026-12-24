import java.lang.ref.WeakReference;
public class WeakBad { public Integer f(WeakReference<String> r) { return r.get(); } }
