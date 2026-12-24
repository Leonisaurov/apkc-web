import java.time.format.ResolverStyle;
public class ResolverGood { public ResolverStyle[] all(){return ResolverStyle.values();} public int f(){return ResolverStyle.STRICT.ordinal();} public ResolverStyle one(){return ResolverStyle.valueOf("STRICT");} }
