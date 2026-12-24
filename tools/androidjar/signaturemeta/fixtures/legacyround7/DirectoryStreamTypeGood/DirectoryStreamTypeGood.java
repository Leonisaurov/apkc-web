import java.nio.file.DirectoryStream;
public class DirectoryStreamTypeGood { public Iterable<String> f(DirectoryStream<String> v) { return v; } }
