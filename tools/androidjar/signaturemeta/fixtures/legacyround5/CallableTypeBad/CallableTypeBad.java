import java.util.concurrent.Callable;
public class CallableTypeBad { public Callable<Integer> f(Callable<String> v) { return v; } }
