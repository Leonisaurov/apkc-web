import java.util.concurrent.Flow.Publisher;
public class PublisherTypeBad { public Publisher<Integer> f(Publisher<String> v) { return v; } }
