import java.time.YearMonth;
import java.time.temporal.TemporalQuery;
public class QueryBad3 { public Integer f(YearMonth t, TemporalQuery<String> q) { return t.query(q); } }
