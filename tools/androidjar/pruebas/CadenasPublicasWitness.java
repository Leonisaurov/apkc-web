final class CadenasPublicasWitness {
    String prueba(StringBuilder builder, StringBuffer buffer, char[] out) {
        builder.ensureCapacity(64);
        builder.setLength(builder.length());
        builder.setCharAt(0, builder.charAt(0));
        builder.getChars(0, builder.length(), out, 0);
        int code = builder.codePointAt(0) + builder.codePointBefore(1);
        int n = builder.codePointCount(0, builder.length());
        int offset = builder.offsetByCodePoints(0, n);
        builder.trimToSize();
        return builder.capacity() + ":" + code + ":" + offset + ":"
            + builder.indexOf("a") + ":" + builder.lastIndexOf("a") + ":"
            + buffer.indexOf("x") + ":" + buffer.lastIndexOf("x") + ":"
            + builder.substring(0) + builder.substring(0, 1) + builder.subSequence(0, 1);
    }
}
