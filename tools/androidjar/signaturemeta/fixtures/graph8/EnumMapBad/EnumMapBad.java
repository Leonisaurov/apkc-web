import java.util.EnumMap;
import java.time.Month;
public class EnumMapBad { public Integer value(EnumMap<Month,Integer> m) { return m.put(Month.JANUARY,"bad"); } }
