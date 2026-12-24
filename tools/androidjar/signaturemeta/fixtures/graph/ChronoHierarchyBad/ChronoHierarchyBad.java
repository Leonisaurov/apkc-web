import java.time.LocalDateTime;
import java.time.chrono.HijrahDate;
import java.time.chrono.ChronoLocalDateTime;
public class ChronoHierarchyBad { public ChronoLocalDateTime<HijrahDate> f(LocalDateTime d) { return d; } }
