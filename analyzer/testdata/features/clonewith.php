<?php

namespace Features\Pipes;

use function PHPStan\dumpType;

class Money
{
    public function __construct(public readonly int $amount, public string $currency = 'a', private int $secret = 1)
    {
    }

    public function with(int $amount): static
    {
        dumpType(clone($this, ['amount' => $amount]));
        dumpType(clone $this); dumpType(clone($this));

        return clone($this, ['amount' => $amount, 'secret' => 2]);
    }

    public static function parse(string $s): self
    {
        return new self((int) $s);
    }

    public function add(int $x): int
    {
        return $this->amount + $x;
    }
}

function clones(Money $m, int $i, ?Money $n, \stdClass $o, \Generator $g): void
{
    dumpType(clone $m);
    dumpType(clone($m));
    dumpType(clone($m, []));
    dumpType(clone($m, ['currency' => 'b']));
    dumpType(clone($m, withProperties: ['currency' => 'b']));
    dumpType(clone($o, ['x' => 1]));
    dumpType(clone(...));
    dumpType(clone $o);
    clone $i;
    clone $n;
    clone $g;
    clone($m, ['missing' => 1]);
    clone($m, ['currency' => 5]);
    clone($m, ['secret' => 5]);
    clone($m, ['amount' => 5]);
    clone($m, 5);
    clone($i, []);
    clone($m, [1]);
}

class PrivateClone
{
    private function __clone()
    {
    }
}

function private_(PrivateClone $p): void
{
    clone $p;
    clone($p, []);
}

function qualified(Money $m): void
{
    dumpType(\clone($m));
    dumpType(\clone($m, []));
    $copy = \clone(...);
    \clone(5);
}
