import java.util.List;
import java.util.stream.Collectors;
import java.util.stream.Stream;
public class StreamCollectGood { public List<String> f(Stream<String> s) { return s.collect(Collectors.toList()); } }
