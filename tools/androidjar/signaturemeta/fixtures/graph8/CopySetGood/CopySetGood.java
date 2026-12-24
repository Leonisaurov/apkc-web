import java.util.concurrent.CopyOnWriteArraySet;
public class CopySetGood { public String value(CopyOnWriteArraySet<String> s) { return s.iterator().next(); } }
