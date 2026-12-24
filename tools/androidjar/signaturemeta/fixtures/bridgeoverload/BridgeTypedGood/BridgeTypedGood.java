import bridgefixture.Box;
class BridgeTypedGood {
    static int call(Box receiver, Box value) { return receiver.map(value); }
}
