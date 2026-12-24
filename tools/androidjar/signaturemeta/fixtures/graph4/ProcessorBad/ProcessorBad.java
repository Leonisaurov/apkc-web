import java.util.concurrent.Flow;
public class ProcessorBad { public Flow.Publisher<String> f(Flow.Processor<String,Integer> p) { return p; } }
