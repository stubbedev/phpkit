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
