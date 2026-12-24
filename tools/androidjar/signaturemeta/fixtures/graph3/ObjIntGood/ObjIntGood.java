import java.util.function.ObjIntConsumer;
public class ObjIntGood { public void f(ObjIntConsumer<String> c) { c.accept("ok",1); } }
