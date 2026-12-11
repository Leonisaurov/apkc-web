static volatile int counter;
__attribute__((constructor)) static void init(void) { counter = 37; }
__attribute__((visibility("default"))) int n2_test_provider(void) { return ++counter; }
