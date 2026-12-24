import java.util.Spliterator;
import java.util.stream.Stream;
import java.util.stream.StreamSupport;
public class StreamGood { public Stream<String> f(Spliterator<String> s) { return StreamSupport.stream(s,false); } }
