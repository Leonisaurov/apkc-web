import java.util.List;
import java.util.stream.Stream;
public class StreamGood { public String f(List<String> xs) { Stream<String> s=xs.stream(); return s.findFirst().orElse("ok"); } }
