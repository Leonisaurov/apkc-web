import java.util.concurrent.CopyOnWriteArraySet;
public class CopySetBad { public Integer value(CopyOnWriteArraySet<String> s) { return s.iterator().next(); } }
