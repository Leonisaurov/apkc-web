import java.util.List;
import java.util.stream.Stream;
public class StreamBad { public Stream<Integer> f(List<String> xs) { return xs.stream(); } }
