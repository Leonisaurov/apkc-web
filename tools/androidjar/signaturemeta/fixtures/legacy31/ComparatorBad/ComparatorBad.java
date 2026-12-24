import java.util.Comparator;
public class ComparatorBad { public int f(Comparator<String> c){return c.compare(Integer.valueOf(1),"b");} }
