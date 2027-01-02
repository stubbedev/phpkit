<?php

namespace App;

final class Quiet
{
    public const NAME = 'quiet';
    public static int $count = 0;
    public readonly int $fixed;
    public int $n = 0;
    public int $late;
    public $any;

    public function __construct(public int $given) {}

    public function n(): int { return $this->n; }

    public function bump(): void { $this->n++; }

    public function half(int $of): int { return $of / 2; }

    public function twice(int $of): float { return $of * 2; }

    #[\Deprecated]
    public function old(): int { return 1; }
}

class Magic implements \ArrayAccess
{
    public string $hooked {
        get { echo 'hook'; return 'x'; }
    }

    public function __get(string $name): int { echo $name; return 1; }

    public function __toString(): string { echo 'text'; return ''; }

    public function offsetExists(mixed $offset): bool { return true; }

    public function offsetGet(mixed $offset): mixed { echo 'item'; return 1; }

    public function offsetSet(mixed $offset, mixed $value): void { echo 'set'; }

    public function offsetUnset(mixed $offset): void {}
}

final class Ended
{
    public function __destruct() { echo 'ended'; }
}
