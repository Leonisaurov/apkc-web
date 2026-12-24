import java.util.concurrent.Flow;
public class FlowBad { public Flow.Publisher<Integer> f(Flow.Publisher<String> p) { return p; } }
