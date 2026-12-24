import java.util.EnumSet;
import java.time.Month;
import java.time.format.ResolverStyle;
public class EnumSetBad { public EnumSet<ResolverStyle> f(Month m){return EnumSet.of(m);} }
