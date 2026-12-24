import java.util.Spliterator;
import java.util.stream.Stream;
import java.util.stream.StreamSupport;
public class StreamBad { public Stream<Integer> f(Spliterator<String> s) { return StreamSupport.stream(s,false); } }
