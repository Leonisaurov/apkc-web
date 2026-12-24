import java.util.stream.Collector.Characteristics;
public class NestedImportGood { public Characteristics[] f(){return Characteristics.values();} public Characteristics g(){return Characteristics.valueOf("CONCURRENT");} }
