import java.nio.file.attribute.FileAttribute;
public class FileAttributeTypeBad { public FileAttribute<Integer> f(FileAttribute<String> v) { return v; } }
