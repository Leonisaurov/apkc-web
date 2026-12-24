import java.lang.ref.SoftReference;
public class SoftReferenceGood { public String f(SoftReference<String> v) { return v.get(); } }
