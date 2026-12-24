class EnumValueOfBad {
    String wrong() { return Enum.valueOf(String.class, "x"); }
}
