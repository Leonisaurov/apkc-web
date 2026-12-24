import java.lang.ref.PhantomReference;
import java.lang.ref.Reference;
public class PhantomTypeGood { public Reference<String> f(PhantomReference<String> v) { return v; } }
