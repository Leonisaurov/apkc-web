import java.lang.ref.PhantomReference;
import java.lang.ref.Reference;
public class PhantomTypeBad { public Reference<Integer> f(PhantomReference<String> v) { return v; } }
