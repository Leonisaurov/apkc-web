import java.time.LocalDate;
import java.time.chrono.ChronoLocalDateTime;
public class ChronoBad { public String f(ChronoLocalDateTime<LocalDate> d) { return d.toLocalDate(); } }
