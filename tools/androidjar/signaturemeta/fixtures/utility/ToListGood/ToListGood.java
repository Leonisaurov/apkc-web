import java.util.List;
import java.util.stream.Collectors;
import java.util.stream.Collector;
public class ToListGood { public Collector<String,?,List<String>> f() { return Collectors.<String>toList(); } }
