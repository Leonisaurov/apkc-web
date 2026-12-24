import java.nio.file.DirectoryStream;
public class DirectoryStreamTypeBad { public Iterable<Integer> f(DirectoryStream<String> v) { return v; } }
