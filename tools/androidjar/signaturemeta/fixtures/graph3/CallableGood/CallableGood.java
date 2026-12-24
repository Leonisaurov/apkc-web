import java.util.concurrent.Callable;
public class CallableGood { public String f(Callable<String> c) throws Exception { return c.call(); } }
