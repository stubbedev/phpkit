<?php

namespace LambdaCallsMethod;

final class Counter
{
    public int|string $n = 5;
    public int|string $kept = 5;

    public function bump(int $by): void
    {
        $this->n = 'x' . $by;
    }

    public function read(): int|string
    {
        return $this->kept;
    }
}

function atOnce(Counter $counter)
{
    $counter->n = 5;
    (function () use ($counter) {
        $counter->bump(1);
    })();
    $result = $counter->n;

    return $result;
}

function arrow(Counter $counter)
{
    $counter->n = 5;
    $bump = fn () => $counter->bump(1);
    $bump();
    $result = $counter->n;

    return $result;
}

function reads(Counter $counter)
{
    $counter->kept = 5;
    $read = fn () => $counter->read();
    $read();
    $result = $counter->kept;

    return $result;
}
