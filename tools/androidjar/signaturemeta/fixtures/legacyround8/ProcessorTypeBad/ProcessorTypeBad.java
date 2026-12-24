import java.util.concurrent.Flow.Processor;
import java.util.concurrent.Flow.Publisher;
public class ProcessorTypeBad { public Publisher<String> f(Processor<String,Integer> v) { return v; } }
