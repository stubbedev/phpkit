<?php

namespace Features\NoDiscard;

#[\NoDiscard]
function result(): int
{
    return 1;
}

#[\NoDiscard('because')]
function void_(): void
{
}

#[\NoDiscard]
function never_(): never
{
    exit();
}

class Discard
{
    #[\NoDiscard]
    public function f(): int
    {
        return rand();
    }

    #[\NoDiscard]
    public static function s(): int
    {
        return rand();
    }

    #[\NoDiscard]
    public function __construct()
    {
    }

    #[\NoDiscard]
    public int $prop = 1;
}

function discards(Discard $d): void
{
    result();
    (void) result();
    $d->f();
    (void) $d->f();
    Discard::s();
    $x = result();
    5 |> result(...);
    result(...);
    (void) strlen('a');
}

function closures(Discard $d): void
{
    $long = #[\NoDiscard] function (): int { return random_int(1, 2); };
    $long();
    $short = #[\NoDiscard] fn (): int => random_int(1, 2);
    $short();
    (void) $short();
    $used = $short();
    $made = result(...);
    $made();
    $method = $d->f(...);
    $method();
}
