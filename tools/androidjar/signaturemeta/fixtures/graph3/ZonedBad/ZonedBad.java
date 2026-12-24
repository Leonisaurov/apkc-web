import java.time.ZonedDateTime;
import java.time.chrono.HijrahDate;
import java.time.chrono.ChronoZonedDateTime;
public class ZonedBad { public ChronoZonedDateTime<HijrahDate> f(ZonedDateTime z) { return z; } }
