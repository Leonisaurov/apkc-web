import java.nio.channels.CompletionHandler;
public class CompletionTypeBad { public CompletionHandler<Integer,String> f(CompletionHandler<String,Integer> v) { return v; } }
