import java.nio.file.FileVisitResult;
public class VisitGood { public FileVisitResult[] all(){return FileVisitResult.values();} public FileVisitResult one(){return FileVisitResult.valueOf("CONTINUE");} }
