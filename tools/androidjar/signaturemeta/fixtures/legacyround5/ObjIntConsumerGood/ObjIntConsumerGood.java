import java.util.function.ObjIntConsumer;
public class ObjIntConsumerGood { public void f(ObjIntConsumer<String> v) { v.accept("a",1); } }
