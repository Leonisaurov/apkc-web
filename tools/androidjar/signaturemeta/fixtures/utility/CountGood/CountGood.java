import java.util.stream.Collectors;
import java.util.stream.Collector;
public class CountGood { public Collector<String,?,Long> f() { return Collectors.counting(); } }
