import java.util.stream.Collector;
public class NestedGood { public Collector.Characteristics[] f(){return Collector.Characteristics.values();} public Collector.Characteristics g(){return Collector.Characteristics.valueOf("CONCURRENT");} }
