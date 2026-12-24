class EnumWrongArgumentBad {
    enum Simple { FIRST }
    enum Argumented {
        FIRST(1);
        Argumented(int value) {}
    }
    static <E extends Enum<E>> E preserve(E input) { return input; }
    Argumented wrong(Simple value) { return preserve(value); }
}
