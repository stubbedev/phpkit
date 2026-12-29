<?php

namespace UntypedGenerators;

class Counter
{
    public int $n = 0;
}

function raising(Counter $counter)
{
    yield 1;
    $counter->n = 2;
    yield 2;
}

function iterated(Counter $counter): bool
{
    $counter->n = 1;
    foreach (raising($counter) as $step) {
    }
    return $counter->n === 1;
}
