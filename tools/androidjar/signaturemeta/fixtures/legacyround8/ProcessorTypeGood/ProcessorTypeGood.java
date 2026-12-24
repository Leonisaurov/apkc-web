import java.util.concurrent.Flow.Processor;
import java.util.concurrent.Flow.Publisher;
public class ProcessorTypeGood { public Publisher<Integer> f(Processor<String,Integer> v) { return v; } }
