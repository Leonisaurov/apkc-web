import java.lang.InheritableThreadLocal;
public class ThreadLocalBad { public Integer f(InheritableThreadLocal<String> v) { return v.get(); } }
