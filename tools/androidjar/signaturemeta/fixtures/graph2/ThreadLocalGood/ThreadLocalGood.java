public class ThreadLocalGood { public String f(ThreadLocal<String> t) { t.set("ok"); return t.get(); } }
