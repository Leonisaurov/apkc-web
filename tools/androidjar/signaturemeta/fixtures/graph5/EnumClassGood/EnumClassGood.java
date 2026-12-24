import java.time.Month;
public class EnumClassGood { public Class<Month> f(Enum<Month> e){return e.getDeclaringClass();} }
