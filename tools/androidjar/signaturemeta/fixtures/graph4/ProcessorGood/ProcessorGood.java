import java.util.concurrent.Flow;
public class ProcessorGood { public Flow.Publisher<Integer> f(Flow.Processor<String,Integer> p) { return p; } public Flow.Subscriber<String> g(Flow.Processor<String,Integer> p) { return p; } }
