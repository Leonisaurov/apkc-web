import java.util.concurrent.ConcurrentHashMap;
public final class KeySetMap {
  ConcurrentHashMap type(ConcurrentHashMap.KeySetView s) { return s.getMap(); }
}
