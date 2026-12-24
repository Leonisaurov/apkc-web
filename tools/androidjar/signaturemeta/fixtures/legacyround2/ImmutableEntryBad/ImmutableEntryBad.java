import java.util.AbstractMap.SimpleImmutableEntry;
public class ImmutableEntryBad { public Integer f(SimpleImmutableEntry<String,Integer> v) { return v.getKey(); } }
