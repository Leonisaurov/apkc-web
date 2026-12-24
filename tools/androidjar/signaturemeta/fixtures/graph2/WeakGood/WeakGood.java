import java.lang.ref.WeakReference;
public class WeakGood { public String f(WeakReference<String> r) { return r.get(); } }
