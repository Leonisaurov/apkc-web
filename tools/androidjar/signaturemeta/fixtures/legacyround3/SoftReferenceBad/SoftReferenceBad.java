import java.lang.ref.SoftReference;
public class SoftReferenceBad { public Integer f(SoftReference<String> v) { return v.get(); } }
