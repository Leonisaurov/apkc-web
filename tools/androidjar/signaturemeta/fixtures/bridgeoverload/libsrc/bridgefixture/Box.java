package bridgefixture;
public class Box implements Mapper<Box> {
    public int map(Box value) { return 1; }
    public int map(int value) { return 2; }
}
