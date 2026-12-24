import java.lang.ref.WeakReference;
public class WeakReferenceGood { public String f(WeakReference<String> v) { return v.get(); } }
