import java.util.Collection;
import java.util.concurrent.ConcurrentHashMap;
public final class KeySetInherited {
   void clear(ConcurrentHashMap.KeySetView s) { s.clear(); }
   boolean contains(ConcurrentHashMap.KeySetView s, Collection c) { return s.containsAll(c); }
   boolean empty(ConcurrentHashMap.KeySetView s) { return s.isEmpty(); }
   boolean remove(ConcurrentHashMap.KeySetView s, Collection c) { return s.removeAll(c); }
   boolean retain(ConcurrentHashMap.KeySetView s, Collection c) { return s.retainAll(c); }
   int size(ConcurrentHashMap.KeySetView s) { return s.size(); }
   Object[] array(ConcurrentHashMap.KeySetView s) { return s.toArray(); }
   Object[] array(ConcurrentHashMap.KeySetView s,Object[] a) { return s.toArray(a); }
   String text(ConcurrentHashMap.KeySetView s) { return s.toString(); }
}
