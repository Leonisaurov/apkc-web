import java.time.YearMonth;
import java.time.temporal.TemporalQuery;
public class QueryGood3 { public String f(YearMonth t, TemporalQuery<String> q) { return t.query(q); } }
