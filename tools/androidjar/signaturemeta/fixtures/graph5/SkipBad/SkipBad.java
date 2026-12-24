import java.util.concurrent.ConcurrentSkipListMap;
public class SkipBad { public Integer f(ConcurrentSkipListMap<Integer,String> m){return m.floorKey("wrong");} }
