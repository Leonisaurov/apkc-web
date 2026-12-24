import java.util.List;
import java.util.stream.Collectors;
import java.util.stream.Stream;
public class StreamCollectBad { public List<Integer> f(Stream<String> s) { return s.collect(Collectors.toList()); } }
