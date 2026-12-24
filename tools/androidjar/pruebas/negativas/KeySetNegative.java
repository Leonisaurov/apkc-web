import java.util.concurrent.ConcurrentHashMap;
public final class KeySetNegative {
  ConcurrentHashMap type(ConcurrentHashMap.KeySetView s) { return s.getMap(1); }
}
