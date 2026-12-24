public class ThreadLocalBad { public void f(ThreadLocal<String> t) { t.set(Integer.valueOf(1)); } }
