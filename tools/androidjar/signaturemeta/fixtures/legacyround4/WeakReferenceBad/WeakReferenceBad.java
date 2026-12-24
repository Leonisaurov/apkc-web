import java.lang.ref.WeakReference;
public class WeakReferenceBad { public Integer f(WeakReference<String> v) { return v.get(); } }
