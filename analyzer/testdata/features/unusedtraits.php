<?php
namespace Features\UnusedTraits;
#[\Missing]
trait T {
    #[\Missing] public int $a = 1;
    #[\Missing] public function f(int $x = null, #[\Missing] int $y): void {}
    public function g(int $a = 1, int $b, int $c = new \stdClass()): void {}
}
#[\Missing]
trait U {
    #[\Missing] public int $a = 1;
    #[\Missing] public function f(int $x = null, #[\Missing] int $y): void {}
    public function g(int $a = 1, int $b, int $c = new \stdClass()): void {}
}
class X { use U; }
