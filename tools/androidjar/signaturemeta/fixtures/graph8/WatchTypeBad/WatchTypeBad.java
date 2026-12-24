import java.nio.file.WatchEvent;
public class WatchTypeBad { public WatchEvent<Integer> type(WatchEvent<String> e) { return e; } }
