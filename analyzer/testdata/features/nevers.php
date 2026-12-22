<?php

namespace Features\Nevers;

use function PHPStan\dumpType;

function stop(): never
{
    exit(1);
}

function falls(int $i): never
{
    if ($i) {
        exit();
    }
}

function empty_(): never
{
}

function loops(): never
{
    while (true) {
    }
}

function param(never $x): void
{
}

class P
{
    public never $x;

    public function f(): int
    {
        return 1;
    }

    public function narrowed(?int $x): int
    {
        if ($x === null) {
            stop();
        }
        dumpType($x);

        return $x;
    }

    public function after(): int
    {
        stop();
        echo 'x';
    }
}

class Q extends P
{
    public function f(): never
    {
        throw new \Exception();
    }
}

class R extends Q
{
    public function f(): int
    {
        return 1;
    }
}

function nullableNever(): ?never
{
    exit();
}

function unionNever(): int|never
{
    exit();
}

function types(?int $a): void
{
    dumpType(stop());
}

function types2(?int $a): void
{
    $b = $a ?? stop();
    dumpType($b);
    $c = fn (): never => stop();
    dumpType($c);
}
