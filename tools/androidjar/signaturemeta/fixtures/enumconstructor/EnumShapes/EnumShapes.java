// Independent Java language witness; not Android implementation or SDK.
class EnumShapes {
    enum Simple { FIRST, SECOND, THIRD }
    enum Argumented {
        FIRST(0), SECOND(1), THIRD(2);
        Argumented(int value) {}
    }
    static <E extends Enum<E>> E preserve(E input) { return input; }
    Simple simple(Simple value) { return preserve(value); }
    Argumented argumented(Argumented value) { return preserve(value); }
}
