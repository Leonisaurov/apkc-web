import java.util.EnumMap;
import java.time.Month;
public class EnumMapGood { public Integer value(EnumMap<Month,Integer> m) { return m.put(Month.JANUARY,Integer.valueOf(1)); } }
