import java.util.concurrent.Flow.Publisher;
public class PublisherTypeGood { public Publisher<String> f(Publisher<String> v) { return v; } }
