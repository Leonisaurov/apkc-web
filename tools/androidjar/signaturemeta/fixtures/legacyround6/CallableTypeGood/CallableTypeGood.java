import java.util.concurrent.Callable;
public class CallableTypeGood { public Callable<String> f(Callable<String> v) { return v; } }
