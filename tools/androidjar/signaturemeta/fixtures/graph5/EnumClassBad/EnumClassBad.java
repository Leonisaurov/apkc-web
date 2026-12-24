import java.time.Month;
import java.time.format.ResolverStyle;
public class EnumClassBad { public Class<ResolverStyle> f(Enum<Month> e){return e.getDeclaringClass();} }
