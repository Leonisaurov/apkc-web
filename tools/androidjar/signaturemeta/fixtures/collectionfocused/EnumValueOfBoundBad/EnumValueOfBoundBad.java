class EnumValueOfBoundBad {
    Object wrong(Class<String> type) {
        return Enum.valueOf(type, "bad");
    }
}
