<?php

namespace App\Names;

interface Counts
{
    public function count(int $total): int;
}

abstract class Base
{
    public function run(int $count, string $label): void {}

    public function each(int $first, int $second): void {}

    /** @no-named-arguments */
    public function positional(int $first): void {}

    public function __call(string $name, array $arguments): mixed { return null; }
}

abstract class Middle extends Base
{
    public function run(int $number, string $label): void {}
}

final class Child extends Middle implements Counts, \ArrayAccess
{
    public function run(int $number, string $text): void {}

    public function each(int ...$numbers): void {}

    public function positional(int $other): void {}

    public function __call(string $method, array $arguments): mixed { return null; }

    public function count(int $sum): int { return $sum; }

    public function offsetExists(mixed $key): bool { return true; }

    public function offsetGet(mixed $key): mixed { return null; }

    public function offsetSet(mixed $key, mixed $value): void {}

    public function offsetUnset(mixed $key): void {}
}
