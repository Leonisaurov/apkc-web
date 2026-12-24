import java.util.concurrent.Callable;
public class CallableBad { public Integer f(Callable<String> c) throws Exception { return c.call(); } }
