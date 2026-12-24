import java.time.chrono.ChronoLocalDateTime;
import java.time.LocalDate;
public class ChronoBad { public String f(ChronoLocalDateTime<LocalDate> v) { return v.toLocalDate(); } }
