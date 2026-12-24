import bridgefixture.Box;
class BridgeWrongBad {
    static int call(Box receiver) { return receiver.map("not-a-box"); }
}
