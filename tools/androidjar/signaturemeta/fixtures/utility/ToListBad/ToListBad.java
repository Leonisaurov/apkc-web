import java.util.List;
import java.util.stream.Collectors;
import java.util.stream.Collector;
public class ToListBad { public Collector<Integer,?,List<Integer>> f() { return Collectors.<String>toList(); } }
