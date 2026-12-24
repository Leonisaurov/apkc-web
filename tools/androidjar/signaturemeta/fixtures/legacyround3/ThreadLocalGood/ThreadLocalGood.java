import java.lang.InheritableThreadLocal;
public class ThreadLocalGood { public String f(InheritableThreadLocal<String> v) { return v.get(); } }
