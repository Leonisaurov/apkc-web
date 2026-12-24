import java.util.stream.Collectors;
import java.util.stream.Collector;
public class CountBad { public Collector<String,?,Integer> f() { return Collectors.counting(); } }
