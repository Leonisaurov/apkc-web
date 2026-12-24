import java.util.concurrent.Flow;
public class FlowGood { public Flow.Publisher<String> f(Flow.Publisher<String> p) { return p; } }
