<?php

namespace Before
{
    function same(int $a, string ...$rest): int { return $a; }
    function fewer(int $a, int $b): int { return $a; }
    function more(int $a): int { return $a; }
    function added(int $a): int { return $a; }
    function required(int $a = 1): int { return $a; }
    function renamed(int $a, int $b): int { return $a; }
    function wider(int $a): int|string { return $a; }
    function narrower(int|string $a): int { return 1; }
    function typed($a) { return $a; }
    function untyped(int $a): int { return $a; }
    function referred(array &$a, array $b): void {}
    function &returned(array &$a): array { return $a; }
    function gathers(int $a, int $b): void {}
    function refusing(int $a, string $b): void {}
    function spreads(int ...$a): void {}

    abstract class Shape
    {
        public function shown(): static { return $this; }
        public function bound(): void {}
        public static function free(): void {}
        public function done(): void {}
        public function made(self $other): self { return $other; }
        protected function opened(): void {}
    }
}

namespace After
{
    function same(int $a, string ...$rest): int { return $a; }
    function fewer(int $a): int { return $a; }
    function more(int $a, int $b): int { return $a; }
    function added(int $a, int $b = 2): int { return $a; }
    function required(int $a): int { return $a; }
    function renamed(int $b, int $a): int { return $a; }
    function wider(int $a): int { return $a; }
    function narrower(int $a): int|null { return 1; }
    function typed(int $a): int { return $a; }
    function untyped($a) { return $a; }
    function referred(array $a, array &$b): void {}
    function returned(array &$a): array { return $a; }
    function gathers(int ...$a): void {}
    function refusing(int ...$a): void {}
    function spreads(int $a): void {}

    abstract class Shape
    {
        protected function shown(): static { return $this; }
        public static function bound(): void {}
        public function free(): void {}
        abstract public function done(): void;
        public function made(self $other): self { return $other; }
        public function opened(): void {}
    }
}
